package storage // pacote (namespace) deste arquivo

import (
    "context"        // contexto para cancelamento/timeouts (similar a propagação de contexto em Java)
    "database/sql"   // pacote padrão de acesso a DB (interfaces + pool)
    "errors"         // utilidades para comparar/embrulhar erros
    "go-api-sample/domain" // seu pacote de domínio (modelos/Tipos)
    "time"           // utilidades de tempo/data

    _ "modernc.org/sqlite" // import com identificador em branco: executa init() do driver para registrar o "sqlite"
)

// Store guarda um *sql.DB.
// Analogamente ao Spring, seria um Repository; aqui guardamos o handle/pool do DB.
type Store struct {
    DB *sql.DB // ponteiro para sql.DB (pool de conexões/handle), evitar copiar struct pesado
}

// NewInMemory cria um DB SQLite em memória (compartilhado).
// DSN controlado por query string; cache=shared permite múltiplas conexões no mesmo DB em memória.
// Retorna (*Store, error) no estilo Go.
func NewInMemory() (*Store, error) {
    dsn := "file:memdb1?mode=memory&cache=shared" // Data Source Name para SQLite em memória
    db, err := sql.Open("sqlite", dsn) // abre um handle; não garante conexão imediata
    if err != nil {                     // padrão de tratamento de erro em Go
        return nil, err                 // retorna erro ao chamador
    }
    db.SetMaxOpenConns(1) // limita conexões; SQLite não lida bem com muitas escritas concorrentes

    s := &Store{DB: db}   // & literal composto: cria Store e retorna ponteiro
    if err := s.migrate(); err != nil { // executa migração simples ao iniciar
        return nil, err
    }
    return s, nil // sucesso: retorna store e nil de erro
}

// migrate cria tabela(s) se não existirem (DDL simples).
func (s *Store) migrate() error { // método com receiver *Store (similar a método de instância)
    schema := `
CREATE TABLE IF NOT EXISTS tasks (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    title TEXT NOT NULL,
    notes TEXT NOT NULL DEFAULT '',
    status TEXT NOT NULL DEFAULT 'PENDING',
    created_at DATETIME NOT NULL,
    updated_at DATETIME NOT NULL
);` // string raw literal com crases preserva quebras/aspas
    _, err := s.DB.Exec(schema) // Exec executa sem retornar rows (DDL/DML)
    return err                  // em Go, retornar o erro é comum em vez de lançar exceção
}

// CreateTask insere uma nova task e retorna o ID gerado (auto-increment).
func (s *Store) CreateTask(ctx context.Context, t *domain.Task) (int64, error) { // t é ponteiro para modificar o objeto
    now := time.Now().UTC()             // usar UTC evita ambiguidades de fuso/horário de verão
    t.Status = domain.StatusPending     // default de negócio
    t.CreatedAt, t.UpdatedAt = now, now // inicializa created/updated

    res, err := s.DB.ExecContext(ctx,   // ExecContext respeita cancelamentos/timeouts do ctx
        `INSERT INTO tasks (title, notes, status, created_at, updated_at)
         VALUES (?, ?, ?, ?, ?)`,       // placeholders posicional no SQLite ("?"), equivalente a PreparedStatement
        t.Title, t.Notes, t.Status, t.CreatedAt, t.UpdatedAt)
    if err != nil {
        return 0, err // 0 como ID em erro; padrão em Go é retornar valor zero + erro
    }
    return res.LastInsertId() // obtém o ID auto-gerado pela inserção
}

// GetTask busca por ID; retorna (*Task, nil) se achou ou (nil, nil) se não achou.
func (s *Store) GetTask(ctx context.Context, id int64) (*domain.Task, error) {
    row := s.DB.QueryRowContext(ctx, // QueryRowContext retorna um wrapper p/ uma única linha
        `SELECT id, title, notes, status, created_at, updated_at
           FROM tasks WHERE id = ?`, id)

    var t domain.Task                                  // valor local
    if err := row.Scan(&t.ID, &t.Title, &t.Notes, &t.Status, &t.CreatedAt, &t.UpdatedAt); err != nil { // Scan precisa de ponteiros para preencher
        if errors.Is(err, sql.ErrNoRows) {             // compara erro específico: nenhuma linha encontrada
            return nil, nil // convenção: not found sem erro
        }
        return nil, err // erro real do Scan/driver
    }
    return &t, nil // retorna ponteiro para a task populada
}

// ListTasks retorna todas as tasks (exemplo simples).
func (s *Store) ListTasks(ctx context.Context) ([]domain.Task, error) {
    rows, err := s.DB.QueryContext(ctx, // QueryContext retorna múltiplas linhas, iteradas com Next
        `SELECT id, title, notes, status, created_at, updated_at
           FROM tasks ORDER BY id`)
    if err != nil {
        return nil, err // erro ao executar a query
    }
    defer rows.Close() // garante fechamento de recursos (como ResultSet)

    var out []domain.Task
    for rows.Next() { // iteração linha a linha
        var t domain.Task
        if err := rows.Scan(&t.ID, &t.Title, &t.Notes, &t.Status, &t.CreatedAt, &t.UpdatedAt); err != nil {
            return nil, err // erro de varredura/conversão
        }
        out = append(out, t) // adiciona valor (cópia) ao slice
    }
    return out, rows.Err() // retorna erro de iteração, se houve
}

// UpdateTask faz update parcial: só atualiza campos não-nulos; retorna (nil, nil) se não existe.
func (s *Store) UpdateTask(ctx context.Context, id int64, title, notes *string, status *domain.TaskStatus) (*domain.Task, error) {
    // primeiro busca
    t, err := s.GetTask(ctx, id) // reutiliza método de leitura
    if err != nil || t == nil {
        return t, err // se não achou, t==nil; retorno segue convenção
    }

    // aplica parciais: desreferencia ponteiros opcionais quando presentes
    if title != nil {
        t.Title = *title // *title acessa o valor apontado
    }
    if notes != nil {
        t.Notes = *notes
    }
    if status != nil {
        t.Status = *status
    }
    t.UpdatedAt = time.Now().UTC() // atualiza timestamp

    // persiste alterações
    _, err = s.DB.ExecContext(ctx,
        `UPDATE tasks SET title=?, notes=?, status=?, updated_at=? WHERE id=?`,
        t.Title, t.Notes, t.Status, t.UpdatedAt, id)
    if err != nil {
        return nil, err
    }
    return t, nil // retorna a entidade atualizada
}

// DeleteTask remove por ID; retorna true se ao menos uma linha foi afetada.
func (s *Store) DeleteTask(ctx context.Context, id int64) (bool, error) {
    res, err := s.DB.ExecContext(ctx, `DELETE FROM tasks WHERE id=?`, id) // DML com placeholder
    if err != nil {
        return false, err
    }
    n, _ := res.RowsAffected() // ignora erro aqui por simplicidade
    return n > 0, nil
}

// MarkProcessed marca a task como PROCESSED (exemplo de atualização indireta).
func (s *Store) MarkProcessed(ctx context.Context, id int64) (*domain.Task, error) {
    status := domain.StatusProcessed        // variável local
    return s.UpdateTask(ctx, id, nil, nil, &status) // &status passa ponteiro conforme assinatura exige
}
