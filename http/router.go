package httpapi

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	httpSwagger "github.com/swaggo/http-swagger/v2"
)

// Routes devolve um http.Handler (é o que o *http.Server* espera).
// Middlewares: RequestID (traça requisições), Logger (logs), Recoverer (evita panics quebrarem o servidor).
func (a *API) Routes() http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.RequestID, middleware.RealIP, middleware.Logger, middleware.Recoverer)

	r.Route("/v1", func(r chi.Router) {
		r.Get("/tasks", a.ListTasks)
		r.Post("/tasks", a.CreateTask)
		r.Get("/tasks/{id}", a.GetTask)
		r.Put("/tasks/{id}", a.UpdateTask)
		r.Delete("/tasks/{id}", a.DeleteTask)

		// ÚNICO endpoint assíncrono do projeto:
		r.Post("/tasks/{id}/process", a.EnqueueProcess)
	})

	// Healthcheck simples
	r.Get("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("ok"))
	})

	// Swagger UI (depois de gerar com 'make swagger'): acessível em /swagger/index.html
	r.Get("/swagger/*", httpSwagger.Handler(
		httpSwagger.URL("/swagger/doc.json"),
	))

	return r
}
