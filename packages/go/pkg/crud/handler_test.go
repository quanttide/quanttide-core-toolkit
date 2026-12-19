package crud_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/quanttide/quanttide-core-toolkit/packages/go/pkg/crud"
	"github.com/quanttide/quanttide-core-toolkit/packages/go/pkg/repo/memory"
)

type item struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

func TestCRUDLifecycle(t *testing.T) {
	store := memory.NewCollection[item]("item")
	h := crud.NewHandler[item](store, crud.Options[item]{
		MergePatch: true,
		Validate: func(v *item) error {
			if v.Name == "" {
				return errValidation
			}
			return nil
		},
	})

	mux := http.NewServeMux()
	h.Register(mux, "/items")
	srv := httptest.NewServer(mux)
	defer srv.Close()

	// Create
	resp := doJSON(t, srv.URL+"/items", http.MethodPost, `{"name":"alpha"}`)
	if resp.Code != http.StatusCreated {
		t.Fatalf("create status = %d", resp.Code)
	}
	var created item
	if err := json.Unmarshal(resp.Body.Bytes(), &created); err != nil {
		t.Fatalf("解析创建响应: %v", err)
	}
	if created.ID == "" {
		t.Fatal("创建响应无 id")
	}

	// List
	resp = doJSON(t, srv.URL+"/items", http.MethodGet, "")
	if resp.Code != http.StatusOK {
		t.Fatalf("list status = %d", resp.Code)
	}

	// Get
	resp = doJSON(t, srv.URL+"/items/"+created.ID, http.MethodGet, "")
	if resp.Code != http.StatusOK {
		t.Fatalf("get status = %d", resp.Code)
	}

	// Update (merge patch)
	resp = doJSON(t, srv.URL+"/items/"+created.ID, http.MethodPut, `{"name":"beta"}`)
	if resp.Code != http.StatusOK {
		t.Fatalf("update status = %d", resp.Code)
	}
	var updated item
	_ = json.Unmarshal(resp.Body.Bytes(), &updated)
	if updated.Name != "beta" || updated.ID != created.ID {
		t.Fatalf("updated = %+v", updated)
	}

	// Delete
	resp = doJSON(t, srv.URL+"/items/"+created.ID, http.MethodDelete, "")
	if resp.Code != http.StatusNoContent {
		t.Fatalf("delete status = %d", resp.Code)
	}

	// Get after delete
	resp = doJSON(t, srv.URL+"/items/"+created.ID, http.MethodGet, "")
	if resp.Code != http.StatusNotFound {
		t.Fatalf("get missing status = %d", resp.Code)
	}
}

func TestCRUDValidation(t *testing.T) {
	store := memory.NewCollection[item]("item")
	h := crud.NewHandler[item](store, crud.Options[item]{
		Validate: func(v *item) error {
			if v.Name == "" {
				return errValidation
			}
			return nil
		},
	})
	mux := http.NewServeMux()
	h.Register(mux, "/items")
	srv := httptest.NewServer(mux)
	defer srv.Close()

	resp := doJSON(t, srv.URL+"/items", http.MethodPost, `{"name":""}`)
	if resp.Code != http.StatusBadRequest {
		t.Fatalf("validation status = %d, want 400", resp.Code)
	}
}

func TestCRUDInvalidJSON(t *testing.T) {
	store := memory.NewCollection[item]("item")
	h := crud.NewHandler[item](store, crud.Options[item]{})
	mux := http.NewServeMux()
	h.Register(mux, "/items")
	srv := httptest.NewServer(mux)
	defer srv.Close()

	resp := doJSON(t, srv.URL+"/items", http.MethodPost, `{`)
	if resp.Code != http.StatusBadRequest {
		t.Fatalf("invalid json status = %d, want 400", resp.Code)
	}
}

func doJSON(t *testing.T, url, method, body string) *httptest.ResponseRecorder {
	t.Helper()
	var reader *bytes.Reader
	if body == "" {
		reader = bytes.NewReader(nil)
	} else {
		reader = bytes.NewReader([]byte(body))
	}
	req, err := http.NewRequest(method, url, reader)
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("do: %v", err)
	}
	defer resp.Body.Close()
	rec := httptest.NewRecorder()
	rec.Code = resp.StatusCode
	_, _ = rec.Body.ReadFrom(resp.Body)
	return rec
}

type validationErr struct{}

func (validationErr) Error() string { return "name required" }

var errValidation = validationErr{}
