package httpapi

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	"task236-moldlineage/internal/service"
	"task236-moldlineage/internal/store"
)

func TestRegisterExposesHealthAndBatchCreation(t *testing.T) {
	db, err := store.Open(t.TempDir() + "/test.db")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	st := store.NewStores(db)
	eng := service.BuildEngine(st.Batches, st.Obs, st.Features, st.Match, st.Relations, st.Snapshots)
	mux := http.NewServeMux()
	NewServer(eng, st).Register(mux)

	health := httptest.NewRecorder()
	mux.ServeHTTP(health, httptest.NewRequest(http.MethodGet, "/api/health", nil))
	if health.Code != http.StatusOK {
		t.Fatalf("health status = %d", health.Code)
	}

	created := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/batches", bytes.NewBufferString(`{"name":"http","source":"test"}`))
	req.Header.Set("Content-Type", "application/json")
	mux.ServeHTTP(created, req)
	if created.Code != http.StatusCreated {
		t.Fatalf("batch status = %d, body=%s", created.Code, created.Body.String())
	}
}
