package domain

import "time"

// TaskStatus é um "tipo nomeado" baseado em string.
// GO vs Spring: lembra um enum, mas aqui é string tipada.
// Você pode restringir os valores na camada de validação.
type TaskStatus string

const (
	StatusPending   TaskStatus = "PENDING"
	StatusProcessed TaskStatus = "PROCESSED"
)

// Task é nossa entidade/DTO.
// GO vs Spring: nada de @Getter/@Setter; exportar (inicial maiúscula) torna o campo público.
type Task struct {
	ID        int64      `json:"id"`         // int64 é comum p/ ID autoincrement
	Title     string     `json:"title"`      // título simples
	Notes     string     `json:"notes"`      // observações
	Status    TaskStatus `json:"status"`     // PENDING/PROCESSED
	CreatedAt time.Time  `json:"created_at"` // instante de criação
	UpdatedAt time.Time  `json:"updated_at"` // instante da última atualização
}
