// Package oss 是 storage 的阿里云 OSS 驱动。引入本包（可 blank import）后，
// storage.New({"oss"}) 即可用：
//
//	import _ "github.com/quanttide/quanttide-core-toolkit/packages/go/pkg/storage/oss"
//
// 端点、桶名与凭据走 storage.Config{Endpoint, Path, AccessKeyID, AccessKeySecret}。
package oss

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"sync"

	"github.com/aliyun/aliyun-oss-go-sdk/oss"

	"github.com/quanttide/quanttide-core-toolkit/packages/go/pkg/storage"
)

func init() {
	storage.Register("oss", func(cfg storage.Config) (storage.Storage, error) { return newStorage(cfg) })
}

// New 直接构造 OSS 驱动。
func New(cfg storage.Config) (storage.Storage, error) {
	return newStorage(cfg)
}

type ossStorage struct {
	bucket *oss.Bucket
}

func newStorage(cfg storage.Config) (storage.Storage, error) {
	if cfg.Path == "" {
		return nil, fmt.Errorf("storage: oss 驱动需要桶名（Path）")
	}
	if cfg.AccessKeyID == "" || cfg.AccessKeySecret == "" {
		return nil, fmt.Errorf("storage: oss 驱动需要 AccessKeyID 与 AccessKeySecret")
	}
	client, err := oss.New(cfg.Endpoint, cfg.AccessKeyID, cfg.AccessKeySecret)
	if err != nil {
		return nil, fmt.Errorf("storage: init oss client: %w", err)
	}
	bucket, err := client.Bucket(cfg.Path)
	if err != nil {
		return nil, fmt.Errorf("storage: use bucket %s: %w", cfg.Path, err)
	}
	return &ossStorage{bucket: bucket}, nil
}

func recordKey(collection, id string) string {
	return strings.Trim(collection, "/") + "/" + id + ".json"
}

// isNoSuchKey 判定服务端「对象不存在」。
func isNoSuchKey(err error) bool {
	var se oss.ServiceError
	if errors.As(err, &se) {
		return se.Code == "NoSuchKey" || se.StatusCode == http.StatusNotFound
	}
	return false
}

// isPreconditionFailed 判定乐观锁冲突。
func isPreconditionFailed(err error) bool {
	var se oss.ServiceError
	return errors.As(err, &se) && se.StatusCode == http.StatusPreconditionFailed
}

// ── 集合面 ──

func (s *ossStorage) List(collection string) ([]byte, error) {
	prefix := strings.Trim(collection, "/") + "/"
	keys := make([]string, 0)

	marker := ""
	for {
		res, err := s.bucket.ListObjects(oss.Prefix(prefix), oss.Marker(marker), oss.MaxKeys(200))
		if err != nil {
			return nil, fmt.Errorf("storage: list %s: %w", collection, err)
		}
		for _, obj := range res.Objects {
			if strings.HasSuffix(obj.Key, ".json") {
				keys = append(keys, obj.Key)
			}
		}
		if !res.IsTruncated {
			break
		}
		marker = res.NextMarker
	}

	sort.Strings(keys)
	raws, err := fetchAll(keys, listReadWorkers, s.GetObject)
	if err != nil {
		return nil, fmt.Errorf("storage: list %s: %w", collection, err)
	}
	items := make([]json.RawMessage, 0, len(keys))
	for _, raw := range raws {
		items = append(items, json.RawMessage(raw))
	}
	return json.Marshal(items)
}

// listReadWorkers 是集合 List 读取对象的并发上限：集合 List 先列键再逐个读对象，
// 串行读取的耗时随记录数线性增长；固定小并发即可把往返摊平且不打爆 OSS 连接。
const listReadWorkers = 16

// fetchAll 以固定并发调用 fetch 读取 keys，结果顺序与 keys 一致；
// 任一失败按 keys 顺序返回首个错误，不返回部分结果。
func fetchAll(keys []string, workers int, fetch func(string) ([]byte, error)) ([][]byte, error) {
	if len(keys) == 0 {
		return [][]byte{}, nil
	}
	if workers < 1 {
		workers = 1
	}
	if workers > len(keys) {
		workers = len(keys)
	}
	out := make([][]byte, len(keys))
	errs := make([]error, len(keys))
	jobs := make(chan int)
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for idx := range jobs {
				raw, err := fetch(keys[idx])
				if err != nil {
					errs[idx] = err
					continue
				}
				out[idx] = raw
			}
		}()
	}
	for i := range keys {
		jobs <- i
	}
	close(jobs)
	wg.Wait()
	for _, err := range errs {
		if err != nil {
			return nil, err
		}
	}
	return out, nil
}

func (s *ossStorage) Get(collection, id string) ([]byte, error) {
	return s.GetObject(recordKey(collection, id))
}

func (s *ossStorage) Create(collection string, data []byte) (string, error) {
	id := storage.NewID()
	if err := s.Put(collection, id, data); err != nil {
		return "", err
	}
	return id, nil
}

func (s *ossStorage) Update(collection, id string, data []byte) error {
	exists, err := s.bucket.IsObjectExist(recordKey(collection, id))
	if err != nil {
		return fmt.Errorf("storage: stat %s/%s: %w", collection, id, err)
	}
	if !exists {
		return fmt.Errorf("storage: %s/%s: %w", collection, id, storage.ErrNotFound)
	}
	return s.Put(collection, id, data)
}

func (s *ossStorage) Put(collection, id string, data []byte) error {
	if !json.Valid(data) {
		return fmt.Errorf("storage: %s/%s: 记录不是合法 JSON", collection, id)
	}
	if err := s.bucket.PutObject(recordKey(collection, id), strings.NewReader(string(data))); err != nil {
		return fmt.Errorf("storage: put %s/%s: %w", collection, id, err)
	}
	return nil
}

func (s *ossStorage) Delete(collection, id string) error {
	exists, err := s.bucket.IsObjectExist(recordKey(collection, id))
	if err != nil {
		return fmt.Errorf("storage: stat %s/%s: %w", collection, id, err)
	}
	if !exists {
		return fmt.Errorf("storage: %s/%s: %w", collection, id, storage.ErrNotFound)
	}
	if err := s.bucket.DeleteObject(recordKey(collection, id)); err != nil {
		return fmt.Errorf("storage: delete %s/%s: %w", collection, id, err)
	}
	return nil
}

// ── 对象面 ──

func (s *ossStorage) GetObject(key string) ([]byte, error) {
	body, err := s.bucket.GetObject(objectKey(key))
	if err != nil {
		if isNoSuchKey(err) {
			return nil, fmt.Errorf("storage: %s: %w", key, storage.ErrNotFound)
		}
		return nil, fmt.Errorf("storage: read %s: %w", key, err)
	}
	defer body.Close()
	raw, err := io.ReadAll(body)
	if err != nil {
		return nil, fmt.Errorf("storage: read %s: %w", key, err)
	}
	return raw, nil
}

func (s *ossStorage) StatObject(key string) (storage.Object, error) {
	meta, err := s.bucket.GetObjectMeta(objectKey(key))
	if err != nil {
		if isNoSuchKey(err) {
			return storage.Object{}, fmt.Errorf("storage: %s: %w", key, storage.ErrNotFound)
		}
		return storage.Object{}, fmt.Errorf("storage: stat %s: %w", key, err)
	}
	return objectFromHeader(objectKey(key), meta), nil
}

func (s *ossStorage) PutObject(key string, data []byte) error {
	_, err := s.PutObjectIfMatch(key, data, "")
	return err
}

func (s *ossStorage) PutObjectIfMatch(key string, data []byte, ifMatch string) (storage.Object, error) {
	opts := []oss.Option{}
	if ifMatch != "" {
		opts = append(opts, oss.IfMatch(ifMatch))
	}
	if err := s.bucket.PutObject(objectKey(key), strings.NewReader(string(data)), opts...); err != nil {
		if isPreconditionFailed(err) {
			return storage.Object{}, fmt.Errorf("storage: %s: %w", key, storage.ErrETagMismatch)
		}
		return storage.Object{}, fmt.Errorf("storage: put %s: %w", key, err)
	}
	return s.StatObject(key)
}

func (s *ossStorage) DeleteObject(key string) error {
	if err := s.bucket.DeleteObject(objectKey(key)); err != nil {
		if isNoSuchKey(err) {
			return nil
		}
		return fmt.Errorf("storage: delete %s: %w", key, err)
	}
	return nil
}

func (s *ossStorage) DeletePrefix(prefix string) error {
	clean := strings.TrimSpace(prefix)
	if strings.Trim(clean, "/") == "" {
		return fmt.Errorf("storage: 拒绝空前缀删除")
	}

	keys := make([]string, 0)
	marker := ""
	for {
		res, err := s.bucket.ListObjects(oss.Prefix(clean), oss.Marker(marker), oss.MaxKeys(200))
		if err != nil {
			return fmt.Errorf("storage: list prefix %s: %w", prefix, err)
		}
		for _, obj := range res.Objects {
			keys = append(keys, obj.Key)
		}
		if !res.IsTruncated {
			break
		}
		marker = res.NextMarker
	}

	for len(keys) > 0 {
		batch := keys
		if len(batch) > 1000 {
			batch = batch[:1000]
		}
		if _, err := s.bucket.DeleteObjects(batch); err != nil {
			return fmt.Errorf("storage: delete prefix %s: %w", prefix, err)
		}
		keys = keys[len(batch):]
	}
	return nil
}

func (s *ossStorage) ListObjects(prefix, delimiter string) (storage.Listing, error) {
	opts := []oss.Option{
		oss.Prefix(objectKey(prefix)),
		oss.MaxKeys(200),
	}
	if delimiter != "" {
		opts = append(opts, oss.Delimiter(delimiter))
	}

	var listing storage.Listing
	marker := ""
	for {
		if marker != "" {
			opts = append(opts, oss.Marker(marker))
		}
		res, err := s.bucket.ListObjects(opts...)
		if err != nil {
			return storage.Listing{}, fmt.Errorf("storage: list %s: %w", prefix, err)
		}
		for _, obj := range res.Objects {
			listing.Objects = append(listing.Objects, storage.Object{
				Key:       obj.Key,
				Size:      obj.Size,
				ETag:      normalizeETag(obj.ETag),
				UpdatedAt: obj.LastModified,
			})
		}
		if delimiter != "" {
			listing.Prefixes = append(listing.Prefixes, res.CommonPrefixes...)
		}
		if !res.IsTruncated {
			break
		}
		marker = res.NextMarker
	}
	return listing, nil
}

func (s *ossStorage) Close() error { return nil }

func objectKey(key string) string {
	return strings.TrimPrefix(key, "/")
}

func normalizeETag(etag string) string {
	return strings.ToUpper(strings.Trim(strings.TrimSpace(etag), `"`))
}

func objectFromHeader(key string, meta http.Header) storage.Object {
	obj := storage.Object{Key: key, ETag: normalizeETag(meta.Get("Etag"))}
	if size := meta.Get("Content-Length"); size != "" {
		if n, err := strconv.ParseInt(size, 10, 64); err == nil {
			obj.Size = n
		}
	}
	if lm := meta.Get("Last-Modified"); lm != "" {
		if t, err := http.ParseTime(lm); err == nil {
			obj.UpdatedAt = t
		}
	}
	return obj
}
