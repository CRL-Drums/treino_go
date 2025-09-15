package test

import (
	"context"
	"encoding/json"

	httpapi "go-api-sample/http"
	"go-api-sample/internal/storage"
	"go-api-sample/worker"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"
)

// newTestServer monta Store + Worker + API e devolve um servidor HTTP de teste.
func newTestServer(t *testing.T) (*httptest.Server, *storage.Store, *worker.Worker) {
	t.Helper()

	store, err := storage.NewInMemory()
	if err != nil {
		t.Fatalf("db: %v", err)
	}

	w := worker.New(store, 8)
	w.Start(context.Background())
	t.Cleanup(w.Stop) // garante stop ao final

	api := &httpapi.API{Store: store, Worker: w}
	ts := httptest.NewServer(api.Routes())
	t.Cleanup(ts.Close)

	return ts, store, w
}

func TestCRUDAndAsync(t *testing.T) {
	ts, _, _ := newTestServer(t)

	// --- CREATE ---
	body := `{"title":"Estudar Go","notes":"CRUD + worker"}`
	res, err := http.Post(ts.URL+"/v1/tasks", "application/json", strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	if res.StatusCode != http.StatusCreated {
		t.Fatalf("expected 201, got %d", res.StatusCode)
	}
	var created map[string]any
	_ = json.NewDecoder(res.Body).Decode(&created)
	res.Body.Close()
	id := int(created["id"].(float64))

	// --- GET ---
	res, _ = http.Get(ts.URL + "/v1/tasks/" + strconv.Itoa(id))
	if res.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 on get, got %d", res.StatusCode)
	}
	res.Body.Close()

	// --- UPDATE ---
	reqBody := `{"notes":"atualizado"}`
	req, _ := http.NewRequest(http.MethodPut, ts.URL+"/v1/tasks/"+strconv.Itoa(id), strings.NewReader(reqBody))
	req.Header.Set("Content-Type", "application/json")
	res, _ = http.DefaultClient.Do(req)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 on update, got %d", res.StatusCode)
	}
	res.Body.Close()

	// --- ASYNC (único) ---
	res, _ = http.Post(ts.URL+"/v1/tasks/"+strconv.Itoa(id)+"/process", "application/json", nil)
	if res.StatusCode != http.StatusAccepted {
		t.Fatalf("expected 202 on enqueue, got %d", res.StatusCode)
	}
	res.Body.Close()

	// aguarda o worker fazer o trabalho (~150ms)
	time.Sleep(300 * time.Millisecond)

	// verifica se ficou PROCESSED
	res, _ = http.Get(ts.URL + "/v1/tasks/" + strconv.Itoa(id))
	defer res.Body.Close()
	var got map[string]any
	_ = json.NewDecoder(res.Body).Decode(&got)
	if got["status"] != "PROCESSED" {
		t.Fatalf("expected PROCESSED, got %v", got["status"])
	}

	// --- DELETE ---
	req, _ = http.NewRequest(http.MethodDelete, ts.URL+"/v1/tasks/"+strconv.Itoa(id), nil)
	res, _ = http.DefaultClient.Do(req)
	if res.StatusCode != http.StatusNoContent {
		t.Fatalf("expected 204 on delete, got %d", res.StatusCode)
	}
}
