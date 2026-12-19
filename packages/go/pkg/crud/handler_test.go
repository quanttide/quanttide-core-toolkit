package crud_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/quanttide/quanttide-core-toolkit/packages/go/pkg/crud"
	"github.com/quanttide/quanttide-core-toolkit/packages/go/pkg/httpx"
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

type mapperFunc func(error) (int, string, string)

func (f mapperFunc) Map(err error) (int, string, string) { return f(err) }

func TestCRUDMapperAndETag(t *testing.T) {
	store := memory.NewCollection[item]("item")
	etag := `"v1"`
	h := crud.NewHandler[item](store, crud.Options[item]{
		Envelope: httpx.Flat,
		Validate: func(v *item) error {
			if v.Name == "" {
				return errValidation
			}
			return nil
		},
		ETag: func() string { return etag },
		Mapper: mapperFunc(func(err error) (int, string, string) {
			var ve *crud.ValidationError
			switch {
			case errors.As(err, &ve):
				return http.StatusBadRequest, ve.Msg, ve.Msg
			case errors.Is(err, crud.ErrInvalidBody):
				return http.StatusBadRequest, "invalid body", "invalid body"
			case errors.Is(err, crud.ErrPreconditionFailed):
				return http.StatusPreconditionFailed, "etag mismatch", "etag mismatch"
			default:
				return http.StatusInternalServerError, "internal_error", err.Error()
			}
		}),
	})
	mux := http.NewServeMux()
	h.Register(mux, "/items")
	srv := httptest.NewServer(mux)
	defer srv.Close()

	resp := doJSON(t, srv.URL+"/items", http.MethodPost, `{"name":""}`)
	if resp.Code != http.StatusBadRequest || !strings.Contains(resp.Body.String(), "name required") {
		t.Fatalf("validation = %d %s", resp.Code, resp.Body.String())
	}
	resp = doJSON(t, srv.URL+"/items", http.MethodPost, `{`)
	if resp.Code != http.StatusBadRequest || !strings.Contains(resp.Body.String(), "invalid body") {
		t.Fatalf("invalid body = %d %s", resp.Code, resp.Body.String())
	}
	resp = doJSON(t, srv.URL+"/items", http.MethodPost, `{"name":"alpha"}`)
	if resp.Code != http.StatusCreated {
		t.Fatalf("create = %d", resp.Code)
	}
	createReq, _ := http.NewRequest(http.MethodPost, srv.URL+"/items", strings.NewReader(`{"name":"alpha"}`))
	createResp, err := http.DefaultClient.Do(createReq)
	if err != nil {
		t.Fatal(err)
	}
	if got := createResp.Header.Get("ETag"); got != etag {
		t.Fatalf("ETag = %q, want %q", got, etag)
	}
	var created item
	_ = json.Unmarshal([]byte(readBody(createResp)), &created)

	req, _ := http.NewRequest(http.MethodPut, srv.URL+"/items/"+created.ID, strings.NewReader(`{"name":"beta"}`))
	req.Header.Set("If-Match", `"stale"`)
	resp2, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	body := readBody(resp2)
	if resp2.StatusCode != http.StatusPreconditionFailed || !strings.Contains(body, "etag mismatch") {
		t.Fatalf("stale If-Match = %d %s", resp2.StatusCode, body)
	}

	req, _ = http.NewRequest(http.MethodPut, srv.URL+"/items/"+created.ID, strings.NewReader(`{"name":"beta"}`))
	req.Header.Set("If-Match", etag)
	resp2, err = http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp2.Body.Close()
	if resp2.StatusCode != http.StatusOK {
		t.Fatalf("matching If-Match = %d", resp2.StatusCode)
	}
	if got := resp2.Header.Get("ETag"); got != etag {
		t.Fatalf("update ETag = %q, want %q", got, etag)
	}
}

func readBody(resp *http.Response) string {
	defer resp.Body.Close()
	b := new(bytes.Buffer)
	_, _ = b.ReadFrom(resp.Body)
	return b.String()
}
