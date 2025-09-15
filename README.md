# Go API Sample (Tasks)

API de treinamento em Go com CRUD de tasks, SQLite em memória, um endpoint assíncrono com worker e documentação via Swagger.

## Recursos

- CRUD completo: cria, lista, busca, atualiza e remove tasks.
- Worker assíncrono: fila em memória que marca tasks como PROCESSED.
- SQLite em memória: simples e sem dependências nativas.
- Swagger/OpenAPI: documentação acessível via navegador.
- Testes de integração: valida CRUD e fluxo assíncrono.

## Como Rodar

- Pré-requisitos: Go 1.23+ instalado.
- Executar a API: `make run` ou `go run ./cmd/api`
- Porta: `:8080`
- Healthcheck: `GET http://localhost:8080/healthz`
- Swagger UI: `GET http://localhost:8080/swagger/index.html`

## Comandos Make

- `run`: sobe o servidor (`cmd/api/main.go`).
- `test`: executa testes (`go test ./...`).
- `tidy`: organiza dependências (`go mod tidy`).
- `swagger`: regenera documentos OpenAPI a partir dos comentários dos handlers.
  - Instalar uma vez: `go install github.com/swaggo/swag/cmd/swag@latest`

## Endpoints

- `GET /v1/tasks`: lista tasks. Vazio retorna `[]`.
- `POST /v1/tasks`: cria task. Body: `{"title":"Estudar Go","notes":"Ler Effective Go"}`
- `GET /v1/tasks/{id}`: busca por id.
- `PUT /v1/tasks/{id}`: update parcial. Exemplos de campos: `{"notes":"atualizado"}`, `{"status":"PROCESSED"}`
- `DELETE /v1/tasks/{id}`: remove por id.
- `POST /v1/tasks/{id}/process`: coloca na fila; resposta 202; worker marca como PROCESSED em ~150ms.

## Exemplos cURL

```bash
curl -X POST http://localhost:8080/v1/tasks \
  -H "Content-Type: application/json" \
  -d '{"title":"Estudar Go","notes":"CRUD + worker"}'

curl http://localhost:8080/v1/tasks

curl -X POST http://localhost:8080/v1/tasks/1/process
```

## Arquitetura

- `cmd/api/main.go`: entrypoint; inicia Store, Worker e servidor HTTP.
- `http/router.go`: define rotas e middlewares (chi).
- `http/handlers.go`: handlers com anotações Swagger e respostas JSON consistentes.
- `internal/storage/sqlite.go`: Store com SQLite em memória e migrações simples.
- `worker/worker.go`: fila em memória e consumidor que marca tasks como PROCESSED.
- `domain/task.go`: entidade `Task` e `TaskStatus`.
- `docs/`: arquivos gerados do Swagger (UI em `/swagger/index.html`).
- `internal/storage/tests/api_integration_test.go`: teste de integração cobrindo CRUD + worker.

## Notas de Implementação

- Listagem vazia responde `200` com `[]` para JSON bem formatado.
- IDs são `int64`; status: `PENDING` ou `PROCESSED`.
- SQLite em memória com `cache=shared` e `SetMaxOpenConns(1)`.

## Testes

- Rodar: `make test`
- O teste `internal/storage/tests/api_integration_test.go` cobre criação, leitura, atualização, enfileiramento, verificação de `PROCESSED` e deleção.

## Roadmap Sugerido

- Persistência em arquivo SQLite opcional para estado entre execuções.
- Paginação e filtros no `GET /v1/tasks`.
- Middleware de CORS e autenticação simples.
- Dockerfile e docker-compose.

