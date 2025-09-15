package httpapi

import (
	"context"
	"encoding/json"
	"go-api-sample/domain"
	"go-api-sample/internal/storage"
	"go-api-sample/worker"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
)

// API agrega dependências (Store, Worker). Poderia ter mais serviços aqui.
type API struct {
	Store  *storage.Store
	Worker *worker.Worker
}

// writeJSON padroniza resposta JSON (status + header + encode).
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v) // ignoramos erro de encoder por simplicidade
}

// --------- CREATE ---------

type createReq struct {
	Title string `json:"title" example:"Estudar Go"`
	Notes string `json:"notes" example:"Ler Effective Go"`
}

// CreateTask godoc
// @Summary      Cria uma Task
// @Description  Cria uma nova task com status PENDING
// @Tags         tasks
// @Accept       json
// @Produce      json
// @Param        body  body   createReq  true  "payload"
// @Success      201   {object} domain.Task
// @Failure      400   {object} map[string]string
// @Failure      500   {object} map[string]string
// @Router       /v1/tasks [post]
func (a *API) CreateTask(w http.ResponseWriter, r *http.Request) {
	var req createReq
	// decode do corpo JSON -> struct Go
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid json"})
		return
	}
	// validação simples
	if req.Title == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "title is required"})
		return
	}
	// monta entidade e delega ao Store (Repository)
	t := &domain.Task{Title: req.Title, Notes: req.Notes}
	id, err := a.Store.CreateTask(r.Context(), t)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	t.ID = id
	writeJSON(w, http.StatusCreated, t)
}

// --------- GET (by id) ---------

// GetTask godoc
// @Summary      Obtém Task por ID
// @Tags         tasks
// @Produce      json
// @Param        id   path   int  true  "ID"
// @Success      200  {object} domain.Task
// @Failure      404  {object} map[string]string
// @Failure      500  {object} map[string]string
// @Router       /v1/tasks/{id} [get]
func (a *API) GetTask(w http.ResponseWriter, r *http.Request) {
	// extrai path param e converte p/ int64
	id, _ := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)

	// busca no Store
	t, err := a.Store.GetTask(r.Context(), id)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	if t == nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "not found"})
		return
	}
	writeJSON(w, http.StatusOK, t)
}

// --------- LIST ---------

// ListTasks godoc
// @Summary      Lista todas as Tasks
// @Tags         tasks
// @Produce      json
// @Success      200  {array}  domain.Task
// @Failure      500  {object} map[string]string
// @Router       /v1/tasks [get]
func (a *API) ListTasks(w http.ResponseWriter, r *http.Request) {
	ts, err := a.Store.ListTasks(r.Context())
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	if ts == nil {
		writeJSON(w, http.StatusOK, []domain.Task{})
		return
	}
	writeJSON(w, http.StatusOK, ts)
}

// --------- UPDATE ---------

type updateReq struct {
	Title  *string            `json:"title,omitempty"` // ponteiro = campo opcional
	Notes  *string            `json:"notes,omitempty"` // idem
	Status *domain.TaskStatus `json:"status,omitempty" enums:"PENDING,PROCESSED"`
}

// UpdateTask godoc
// @Summary      Atualiza campos de uma Task
// @Tags         tasks
// @Accept       json
// @Produce      json
// @Param        id    path   int       true "ID"
// @Param        body  body   updateReq true "payload"
// @Success      200   {object} domain.Task
// @Failure      400   {object} map[string]string
// @Failure      404   {object} map[string]string
// @Failure      500   {object} map[string]string
// @Router       /v1/tasks/{id} [put]
func (a *API) UpdateTask(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)

	var req updateReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid json"})
		return
	}

	t, err := a.Store.UpdateTask(r.Context(), id, req.Title, req.Notes, req.Status)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	if t == nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "not found"})
		return
	}
	writeJSON(w, http.StatusOK, t)
}

// --------- DELETE ---------

// DeleteTask godoc
// @Summary      Remove uma Task
// @Tags         tasks
// @Param        id  path   int  true  "ID"
// @Success      204  "No Content"
// @Failure      404  {object} map[string]string
// @Failure      500  {object} map[string]string
// @Router       /v1/tasks/{id} [delete]
func (a *API) DeleteTask(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)

	ok, err := a.Store.DeleteTask(r.Context(), id)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	if !ok {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "not found"})
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// --------- ASYNC: o único método assíncrono desta API ---------

// EnqueueProcess godoc
// @Summary      Enfileira processamento assíncrono
// @Description  Adiciona a task na fila do worker; ele marcará como PROCESSED depois de ~150ms.
// @Tags         tasks
// @Produce      json
// @Param        id  path  int  true  "ID"
// @Success      202  {object} map[string]string
// @Failure      404  {object} map[string]string
// @Failure      500  {object} map[string]string
// @Router       /v1/tasks/{id}/process [post]
func (a *API) EnqueueProcess(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)

	// primeiro validamos se existe (boas práticas)
	t, err := a.Store.GetTask(context.Background(), id)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	if t == nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "not found"})
		return
	}

	// publicamos o Job no worker — retorno imediato (202 Accepted)
	a.Worker.Enqueue(id)
	writeJSON(w, http.StatusAccepted, map[string]string{"queued": "true"})
}
