package storage_test

import (
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"errors"
	"regexp"
	"strings"
	"testing"

	"github.com/quanttide/quanttide-core-toolkit/packages/go/pkg/storage"
)

func newFile(t *testing.T) storage.Storage {
	t.Helper()
	s, err := storage.New(storage.Config{Driver: "file", Path: t.TempDir()})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	t.Cleanup(func() { _ = s.Close() })
	return s
}

func TestCollectionCRUD(t *testing.T) {
	s := newFile(t)

	id, err := s.Create("apps", []byte(`{"id":"`+`a1","name":"A"}`))
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if id == "" {
		t.Fatal("Create 未返回 ID")
	}

	raw, err := s.Get("apps", id)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if !strings.Contains(string(raw), "A") {
		t.Fatalf("Get = %s", raw)
	}

	if err := s.Update("apps", id, []byte(`{"id":"a1","name":"B"}`)); err != nil {
		t.Fatalf("Update: %v", err)
	}
	if err := s.Update("apps", "missing", []byte(`{}`)); !errors.Is(err, storage.ErrNotFound) {
		t.Fatalf("Update missing err = %v", err)
	}

	list, err := s.List("apps")
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	var arr []map[string]any
	if err := json.Unmarshal(list, &arr); err != nil {
		t.Fatalf("List 不是数组: %v", err)
	}
	if len(arr) != 1 || arr[0]["name"] != "B" {
		t.Fatalf("List = %v", arr)
	}

	if err := s.Delete("apps", id); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if _, err := s.Get("apps", id); !errors.Is(err, storage.ErrNotFound) {
		t.Fatalf("Get after delete err = %v", err)
	}
}

func TestListEmptyIsArray(t *testing.T) {
	s := newFile(t)
	raw, err := s.List("nothing")
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if string(raw) != "[]" {
		t.Fatalf("empty list = %q, want []", raw)
	}
}

func TestObjectLifecycle(t *testing.T) {
	s := newFile(t)
	data := []byte("hello")
	if err := s.PutObject("dir/a.txt", data); err != nil {
		t.Fatalf("PutObject: %v", err)
	}

	got, err := s.GetObject("dir/a.txt")
	if err != nil || string(got) != "hello" {
		t.Fatalf("GetObject = %q, %v", got, err)
	}

	obj, err := s.StatObject("dir/a.txt")
	if err != nil {
		t.Fatalf("StatObject: %v", err)
	}
	sum := md5.Sum(data)
	wantETag := strings.ToUpper(hex.EncodeToString(sum[:]))
	if obj.ETag != wantETag {
		t.Fatalf("ETag = %q, want %q", obj.ETag, wantETag)
	}

	if _, err := s.GetObject("dir/none"); !errors.Is(err, storage.ErrNotFound) {
		t.Fatalf("GetObject missing err = %v", err)
	}
}

func TestPutObjectIfMatch(t *testing.T) {
	s := newFile(t)
	if err := s.PutObject("k", []byte("v1")); err != nil {
		t.Fatalf("put: %v", err)
	}
	obj, err := s.StatObject("k")
	if err != nil {
		t.Fatalf("stat: %v", err)
	}

	if _, err := s.PutObjectIfMatch("k", []byte("v2"), `"WRONG"`); !errors.Is(err, storage.ErrETagMismatch) {
		t.Fatalf("wrong etag err = %v", err)
	}
	if _, err := s.PutObjectIfMatch("k", []byte("v2"), obj.ETag); err != nil {
		t.Fatalf("matching etag: %v", err)
	}
	if got, _ := s.GetObject("k"); string(got) != "v2" {
		t.Fatalf("value = %q", got)
	}
	if _, err := s.PutObjectIfMatch("new", []byte("x"), `"ABC"`); !errors.Is(err, storage.ErrETagMismatch) {
		t.Fatalf("missing object with if-match err = %v", err)
	}
}

func TestListObjects(t *testing.T) {
	s := newFile(t)
	for _, k := range []string{"a/one.txt", "a/two.txt", "a/sub/three.txt", "root.txt"} {
		if err := s.PutObject(k, []byte("x")); err != nil {
			t.Fatalf("put %s: %v", k, err)
		}
	}

	// delimiter "/"：只列当前层
	listing, err := s.ListObjects("a/", "/")
	if err != nil {
		t.Fatalf("ListObjects: %v", err)
	}
	if len(listing.Prefixes) != 1 || listing.Prefixes[0] != "a/sub/" {
		t.Fatalf("prefixes = %v", listing.Prefixes)
	}
	if len(listing.Objects) != 2 {
		t.Fatalf("objects = %v", listing.Objects)
	}

	// 递归
	all, err := s.ListObjects("a/", "")
	if err != nil {
		t.Fatalf("ListObjects recursive: %v", err)
	}
	if len(all.Objects) != 4 {
		t.Fatalf("recursive objects = %v", all.Objects)
	}

	// 部分前缀（不以 / 结尾）按对象键前缀匹配
	partial, err := s.ListObjects("a/on", "")
	if err != nil {
		t.Fatalf("ListObjects partial: %v", err)
	}
	if len(partial.Objects) != 1 || partial.Objects[0].Key != "a/one.txt" {
		t.Fatalf("partial objects = %v", partial.Objects)
	}

	// 目录占位（以 / 结尾的 0 字节对象）也出现在递归对象列表里
	if err := s.PutObject("dir/placeholder/", nil); err != nil {
		t.Fatalf("PutObject dir placeholder: %v", err)
	}
	all, err = s.ListObjects("", "")
	if err != nil {
		t.Fatalf("ListObjects with dir placeholder: %v", err)
	}
	found := false
	for _, obj := range all.Objects {
		if obj.Key == "dir/placeholder/" {
			found = true
		}
	}
	if !found {
		t.Fatalf("目录占位未出现在列举结果: %v", all.Objects)
	}
}

func TestDeletePrefix(t *testing.T) {
	s := newFile(t)
	_ = s.PutObject("a/one", []byte("x"))
	_ = s.PutObject("a/two", []byte("x"))

	if err := s.DeletePrefix("a/"); err != nil {
		t.Fatalf("DeletePrefix: %v", err)
	}
	listing, _ := s.ListObjects("a/", "")
	if len(listing.Objects) != 0 {
		t.Fatalf("删除后仍有对象: %v", listing.Objects)
	}
	if err := s.DeletePrefix(""); err == nil {
		t.Fatal("空前缀删除应报错")
	}
}

func TestUnknownDriver(t *testing.T) {
	if _, err := storage.New(storage.Config{Driver: "nope"}); err == nil {
		t.Fatal("未知驱动应报错")
	}
}

// NewID 生成 UUID v4：规格里的记录 id 一律是 UUID，仓储新建也走它。
func TestNewIDIsUUIDv4(t *testing.T) {
	pattern := regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)
	seen := make(map[string]bool, 100)
	for i := 0; i < 100; i++ {
		id := storage.NewID()
		if !pattern.MatchString(id) {
			t.Fatalf("NewID 不是 UUID v4：%q", id)
		}
		if seen[id] {
			t.Fatalf("NewID 重复：%q", id)
		}
		seen[id] = true
	}
}
