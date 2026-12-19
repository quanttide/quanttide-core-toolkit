package memory_test

import (
	"errors"
	"testing"

	"github.com/quanttide/quanttide-core-toolkit/packages/go/pkg/repo/memory"
	"github.com/quanttide/quanttide-core-toolkit/packages/go/pkg/storage"
)

type item struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

func TestMemoryCRUD(t *testing.T) {
	c := memory.NewCollection[item]("item")

	created, err := c.Create(&item{Name: "alpha"})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if created.ID != "item-1" {
		t.Fatalf("ID = %q, want item-1", created.ID)
	}

	got, err := c.Get(created.ID)
	if err != nil || got.Name != "alpha" {
		t.Fatalf("Get = %+v, %v", got, err)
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

func TestMemoryMissing(t *testing.T) {
	c := memory.NewCollection[item]("item")
	if _, err := c.Get("missing"); !errors.Is(err, storage.ErrNotFound) {
		t.Fatalf("Get missing err = %v", err)
	}
	if _, err := c.Update("missing", &item{}); !errors.Is(err, storage.ErrNotFound) {
		t.Fatalf("Update missing err = %v", err)
	}
	if err := c.Delete("missing"); !errors.Is(err, storage.ErrNotFound) {
		t.Fatalf("Delete missing err = %v", err)
	}
}

func TestMemoryListEmpty(t *testing.T) {
	c := memory.NewCollection[item]("item")
	list, err := c.List()
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if list == nil || len(list) != 0 {
		t.Fatalf("空集合 = %v", list)
	}
}
