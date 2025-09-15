package worker // pacote (namespace) deste arquivo

import (
    "context" // controle de cancelamento/timeout propagado pela call chain
    "log"     // logging simples
    "time"    // temporização/sleep

    "go-api-sample/internal/storage" // dependência do Store para persistência
)

// Job representa uma "mensagem" a ser processada pelo worker.
// Em sistemas orientados a filas, o Job carrega os dados mínimos necessários.
// Aqui: apenas o ID da task que será marcada como PROCESSED.
type Job struct {
    TaskID int64
}

// Worker encapsula:
// - jobs: canal bufferizado (fila em memória) de Jobs.
// - store: acesso ao storage para atualizar estado das tasks.
// - cancel: função para cancelar o contexto e encerrar a goroutine consumidora.
// Em Go, canais (chan) são primitivos de comunicação entre goroutines (threads leves).
type Worker struct {
    jobs   chan Job           // fila: chan bufferizado permite publish sem bloquear até lotar
    store  *storage.Store     // dependência para operações no banco
    cancel context.CancelFunc // guardamos o cancel para encerrar no Stop()
}

// New cria um worker com capacidade de buffer configurável.
// buffer define quantos Jobs cabem na fila antes de o produtor bloquear (backpressure).
func New(store *storage.Store, buffer int) *Worker {
    return &Worker{
        jobs:  make(chan Job, buffer), // make aloca canal; segundo argumento é a capacidade
        store: store,
    }
}

// Enqueue publica um Job na fila.
// Envia no canal: bloqueia apenas se o buffer estiver cheio (aplicando backpressure automático).
func (w *Worker) Enqueue(id int64) {
    w.jobs <- Job{TaskID: id}
}

// Start inicia a goroutine consumidora.
// Analogia Java: pense num executor single-thread que consome de uma BlockingQueue e pode ser cancelado.
// - context.WithCancel cria um contexto derivado com função de cancelamento.
// - Uma goroutine (thread leve do Go) fica em loop com select aguardando:
//   a) cancelamento (ctx.Done()) ou b) chegada de Job no canal.
func (w *Worker) Start(ctx context.Context) {
    ctx, cancel := context.WithCancel(ctx) // derive contexto com cancel
    w.cancel = cancel                      // guarda cancel para Stop()

    go func() { // lança a goroutine consumidora
        for {
            select {
            case <-ctx.Done():
                return // graceful stop ao receber cancel/timeout
            case job := <-w.jobs: // recebe próximo Job (bloqueia se fila vazia)
                // Simula trabalho (I/O/CPU). Em produção, faria a lógica real aqui.
                time.Sleep(150 * time.Millisecond)

                // Processamento: marca task como processada no storage
                if _, err := w.store.MarkProcessed(ctx, job.TaskID); err != nil {
                    log.Printf("worker: erro ao processar task %d: %v", job.TaskID, err)
                }
            }
        }
    }()
}

// Stop sinaliza cancelamento para a goroutine consumidora via context.
// Não fecha o canal jobs aqui para permitir reaproveitar/descartar sem panic;
// o cancel faz a goroutine sair do loop de forma controlada.
func (w *Worker) Stop() {
    if w.cancel != nil {
        w.cancel()
    }
}
