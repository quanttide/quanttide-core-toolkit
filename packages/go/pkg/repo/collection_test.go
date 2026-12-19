package repo_test

import (
	"errors"
	"testing"

	"github.com/quanttide/quanttide-core-toolkit/packages/go/pkg/repo"
	"github.com/quanttide/quanttide-core-toolkit/packages/go/pkg/storage"
)

type item struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

func newCollection(t *testing.T) *repo.Collection[item] {
	t.Helper()
	st, err := storage.New(storage.Config{Driver: "file", Path: t.TempDir()})
	if err != nil {
		t.Fatalf("New storage: %v", err)
	}
	t.Cleanup(func() { _ = st.Close() })
	return repo.NewCollection[item](st, "items")
}

func TestCollectionCRUD(t *testing.T) {
	c := newCollection(t)

	created, err := c.Create(&item{Name: "alpha"})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if created.ID == "" {
		t.Fatal("Create 未注入 ID")
	}

	got, err := c.Get(created.ID)
	if err != nil || got.Name != "alpha" {
		t.Fatalf("Get = %+v, %v", got, err)
	}

	list, err := c.List()
	if err != nil || len(list) != 1 {
		t.Fatalf("List len = %d, %v", len(list), err)
	}

	updated, err := c.Update(created.ID, &item{Name: "beta"})
	if err != nil || updated.Name != "beta" {
		t.Fatalf("Update = %+v, %v", updated, err)
	}

	if err := c.Delete(created.ID); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if _, err := c.Get(created.ID); !errors.Is(err, storage.ErrNotFound) {
		t.Fatalf("Get after delete err = %v", err)
	}
}

func TestCollectionUpdateMissing(t *testing.T) {
	c := newCollection(t)
	if _, err := c.Update("missing", &item{Name: "x"}); !errors.Is(err, storage.ErrNotFound) {
		t.Fatalf("Update missing err = %v", err)
	}
}

func TestCollectionPutSeed(t *testing.T) {
	c := newCollection(t)
	if err := c.Put("prod", &item{Name: "seed"}); err != nil {
		t.Fatalf("Put: %v", err)
	}
	got, err := c.Get("prod")
	if err != nil || got.ID != "prod" || got.Name != "seed" {
		t.Fatalf("Get seed = %+v, %v", got, err)
	}
}

func TestCollectionListEmpty(t *testing.T) {
	c := newCollection(t)
	list, err := c.List()
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if list == nil {
		t.Fatal("空集合应回空切片而非 nil")
	}
	if len(list) != 0 {
		t.Fatalf("len = %d", len(list))
	}
}
