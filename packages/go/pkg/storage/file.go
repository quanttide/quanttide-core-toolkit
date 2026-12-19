package storage

import (
	"crypto/md5"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
)

// fileStorage 是 Storage 的本地文件实现。
//
// 集合面与对象面共用同一套磁盘布局：<root>/<collection>/<id>.json。
// file 与 oss 驱动对集合的键映射因此一致，迁移不改数据形状。
type fileStorage struct {
	mu   sync.RWMutex
	root string
}

func newFileStorage(cfg Config) (Storage, error) {
	path := cfg.Path
	if path == "" {
		path = "data"
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return nil, fmt.Errorf("storage: resolve path: %w", err)
	}
	if err := os.MkdirAll(abs, 0o755); err != nil {
		return nil, fmt.Errorf("storage: create dir: %w", err)
	}
	return &fileStorage{root: abs}, nil
}

// NewID 生成一个随机的 16 字节十六进制 ID，供仓储与驱动共用。
func NewID() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

// objectKey 去掉前导斜杠。
func objectKey(key string) string {
	return strings.TrimPrefix(key, "/")
}

// safeObjectKey 校验对象键不含路径穿越段。
func safeObjectKey(key string) (string, error) {
	k := objectKey(key)
	for _, seg := range strings.Split(k, "/") {
		if seg == ".." {
			return "", fmt.Errorf("storage: 非法对象键 %q", key)
		}
	}
	return k, nil
}

// safeID 校验记录 ID 非空且不含路径分隔。
func safeID(id string) (string, error) {
	if id == "" || strings.ContainsAny(id, `/\`) || strings.Contains(id, "..") {
		return "", fmt.Errorf("storage: 非法记录 ID %q", id)
	}
	return id, nil
}

func (f *fileStorage) recordPath(collection, id string) (string, error) {
	cid, err := safeID(id)
	if err != nil {
		return "", err
	}
	col, err := safeObjectKey(strings.Trim(collection, "/"))
	if err != nil {
		return "", err
	}
	if col == "" {
		return "", fmt.Errorf("storage: 集合名为空")
	}
	return filepath.Join(f.root, filepath.FromSlash(col), cid+".json"), nil
}

func (f *fileStorage) absPath(key string) (string, error) {
	k, err := safeObjectKey(key)
	if err != nil {
		return "", err
	}
	return filepath.Join(f.root, filepath.FromSlash(k)), nil
}

// ── 集合面 ──

// List 返回集合中全部记录的 JSON 数组（按 ID 排序）；集合不存在时回 "[]"。
func (f *fileStorage) List(collection string) ([]byte, error) {
	f.mu.RLock()
	defer f.mu.RUnlock()

	col, err := safeObjectKey(strings.Trim(collection, "/"))
	if err != nil {
		return nil, err
	}
	dir := filepath.Join(f.root, filepath.FromSlash(col))

	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return []byte("[]"), nil
		}
		return nil, fmt.Errorf("storage: list %s: %w", collection, err)
	}

	names := make([]string, 0, len(entries))
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		names = append(names, e.Name())
	}
	sort.Strings(names)

	items := make([]json.RawMessage, 0, len(names))
	for _, name := range names {
		raw, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			return nil, fmt.Errorf("storage: read %s/%s: %w", collection, name, err)
		}
		items = append(items, json.RawMessage(raw))
	}
	return json.Marshal(items)
}

// Get 返回集合中指定 ID 的记录；不存在报 ErrNotFound。
func (f *fileStorage) Get(collection, id string) ([]byte, error) {
	p, err := f.recordPath(collection, id)
	if err != nil {
		return nil, err
	}
	f.mu.RLock()
	defer f.mu.RUnlock()

	raw, err := os.ReadFile(p)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("storage: %s/%s: %w", collection, id, ErrNotFound)
		}
		return nil, fmt.Errorf("storage: read %s/%s: %w", collection, id, err)
	}
	return raw, nil
}

// Create 在集合中创建新记录，返回分配的 ID。
func (f *fileStorage) Create(collection string, data []byte) (string, error) {
	id := NewID()
	if err := f.Put(collection, id, data); err != nil {
		return "", err
	}
	return id, nil
}

// Update 更新已存在的记录；不存在报 ErrNotFound。
func (f *fileStorage) Update(collection, id string, data []byte) error {
	if _, err := f.Get(collection, id); err != nil {
		return err
	}
	return f.Put(collection, id, data)
}

// Put 按指定 ID 写入记录，不存在则建。
func (f *fileStorage) Put(collection, id string, data []byte) error {
	p, err := f.recordPath(collection, id)
	if err != nil {
		return err
	}
	if !json.Valid(data) {
		return fmt.Errorf("storage: %s/%s: 记录不是合法 JSON", collection, id)
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if err := writeFileAtomic(p, data); err != nil {
		return fmt.Errorf("storage: put %s/%s: %w", collection, id, err)
	}
	return nil
}

// Delete 删除集合中指定 ID 的记录；不存在报 ErrNotFound。
func (f *fileStorage) Delete(collection, id string) error {
	p, err := f.recordPath(collection, id)
	if err != nil {
		return err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if err := os.Remove(p); err != nil {
		if os.IsNotExist(err) {
			return fmt.Errorf("storage: %s/%s: %w", collection, id, ErrNotFound)
		}
		return fmt.Errorf("storage: delete %s/%s: %w", collection, id, err)
	}
	return nil
}

// ── 对象面 ──

// GetObject 读一个对象；键不存在报 ErrNotFound。
func (f *fileStorage) GetObject(key string) ([]byte, error) {
	p, err := f.absPath(key)
	if err != nil {
		return nil, err
	}
	f.mu.RLock()
	defer f.mu.RUnlock()

	info, err := os.Stat(p)
	if err == nil && info.IsDir() {
		return []byte{}, nil
	}
	raw, err := os.ReadFile(p)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("storage: %s: %w", key, ErrNotFound)
		}
		return nil, fmt.Errorf("storage: read %s: %w", key, err)
	}
	return raw, nil
}

// StatObject 读单个对象的元信息；键不存在报 ErrNotFound。
func (f *fileStorage) StatObject(key string) (Object, error) {
	p, err := f.absPath(key)
	if err != nil {
		return Object{}, err
	}
	f.mu.RLock()
	defer f.mu.RUnlock()

	info, err := os.Stat(p)
	if err != nil {
		if os.IsNotExist(err) {
			return Object{}, fmt.Errorf("storage: %s: %w", key, ErrNotFound)
		}
		return Object{}, fmt.Errorf("storage: stat %s: %w", key, err)
	}
	if info.IsDir() {
		return Object{Key: strings.TrimPrefix(key, "/") + "/", Size: 0, UpdatedAt: info.ModTime()}, nil
	}
	raw, err := os.ReadFile(p)
	if err != nil {
		return Object{}, fmt.Errorf("storage: read %s: %w", key, err)
	}
	return Object{
		Key:       strings.TrimPrefix(key, "/"),
		Size:      int64(len(raw)),
		ETag:      md5Hex(raw),
		UpdatedAt: info.ModTime(),
	}, nil
}

// PutObject 整份写一个对象；键以 / 结尾时写目录占位（0 字节）。
func (f *fileStorage) PutObject(key string, data []byte) error {
	_, err := f.PutObjectIfMatch(key, data, "")
	return err
}

// PutObjectIfMatch 按可选 If-Match 乐观锁写入对象并返回写入后的元信息。
func (f *fileStorage) PutObjectIfMatch(key string, data []byte, ifMatch string) (Object, error) {
	p, err := f.absPath(key)
	if err != nil {
		return Object{}, err
	}
	f.mu.Lock()
	defer f.mu.Unlock()

	if strings.HasSuffix(objectKey(key), "/") {
		if err := os.MkdirAll(p, 0o755); err != nil {
			return Object{}, fmt.Errorf("storage: mkdir %s: %w", key, err)
		}
		info, err := os.Stat(p)
		if err != nil {
			return Object{}, fmt.Errorf("storage: stat %s: %w", key, err)
		}
		return Object{Key: objectKey(key), Size: 0, UpdatedAt: info.ModTime()}, nil
	}

	if ifMatch != "" {
		cur, readErr := os.ReadFile(p)
		if readErr != nil {
			if os.IsNotExist(readErr) {
				return Object{}, fmt.Errorf("storage: %s: %w", key, ErrETagMismatch)
			}
			return Object{}, fmt.Errorf("storage: read %s: %w", key, readErr)
		}
		if md5Hex(cur) != normalizeETag(ifMatch) {
			return Object{}, fmt.Errorf("storage: %s: %w", key, ErrETagMismatch)
		}
	}

	if err := writeFileAtomic(p, data); err != nil {
		return Object{}, fmt.Errorf("storage: put %s: %w", key, err)
	}
	info, err := os.Stat(p)
	if err != nil {
		return Object{}, fmt.Errorf("storage: stat %s: %w", key, err)
	}
	return Object{
		Key:       objectKey(key),
		Size:      int64(len(data)),
		ETag:      md5Hex(data),
		UpdatedAt: info.ModTime(),
	}, nil
}

// DeleteObject 删除单个对象；对象不存在时幂等返回 nil。
func (f *fileStorage) DeleteObject(key string) error {
	p, err := f.absPath(key)
	if err != nil {
		return err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if err := os.Remove(p); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("storage: delete %s: %w", key, err)
	}
	return nil
}

// DeletePrefix 递归删除指定前缀下的全部对象；拒绝空前缀。
func (f *fileStorage) DeletePrefix(prefix string) error {
	k, err := safeObjectKey(strings.Trim(strings.TrimSpace(prefix), "/"))
	if err != nil {
		return err
	}
	if k == "" {
		return fmt.Errorf("storage: 拒绝空前缀删除")
	}
	p := filepath.Join(f.root, filepath.FromSlash(k))
	f.mu.Lock()
	defer f.mu.Unlock()
	if err := os.RemoveAll(p); err != nil {
		return fmt.Errorf("storage: delete prefix %s: %w", prefix, err)
	}
	return nil
}

// ListObjects 按前缀列举对象与子前缀。
func (f *fileStorage) ListObjects(prefix, delimiter string) (Listing, error) {
	k, err := safeObjectKey(strings.Trim(strings.TrimSpace(prefix), "/"))
	if err != nil {
		return Listing{}, err
	}
	p := filepath.Join(f.root, filepath.FromSlash(k))
	if k != "" {
		p += string(filepath.Separator)
	}

	f.mu.RLock()
	defer f.mu.RUnlock()

	var listing Listing
	if delimiter == "/" {
		entries, err := os.ReadDir(p)
		if err != nil {
			if os.IsNotExist(err) {
				return listing, nil
			}
			return listing, fmt.Errorf("storage: list %s: %w", prefix, err)
		}
		basePrefix := k
		if basePrefix != "" {
			basePrefix += "/"
		}
		for _, e := range entries {
			full := basePrefix + e.Name()
			if e.IsDir() {
				listing.Prefixes = append(listing.Prefixes, full+"/")
				continue
			}
			obj, err := statObjectFile(filepath.Join(p, e.Name()), full)
			if err != nil {
				return listing, err
			}
			listing.Objects = append(listing.Objects, obj)
		}
		sort.Slice(listing.Prefixes, func(i, j int) bool { return listing.Prefixes[i] < listing.Prefixes[j] })
		sort.Slice(listing.Objects, func(i, j int) bool { return listing.Objects[i].Key < listing.Objects[j].Key })
		return listing, nil
	}

	err = filepath.WalkDir(p, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			if os.IsNotExist(walkErr) {
				return nil
			}
			return walkErr
		}
		if d.IsDir() {
			return nil
		}
		rel, err := filepath.Rel(f.root, path)
		if err != nil {
			return err
		}
		key := filepath.ToSlash(rel)
		obj, err := statObjectFile(path, key)
		if err != nil {
			return err
		}
		listing.Objects = append(listing.Objects, obj)
		return nil
	})
	if err != nil {
		if os.IsNotExist(err) {
			return Listing{}, nil
		}
		return Listing{}, fmt.Errorf("storage: walk %s: %w", prefix, err)
	}
	sort.Slice(listing.Objects, func(i, j int) bool { return listing.Objects[i].Key < listing.Objects[j].Key })
	return listing, nil
}

// Close 释放资源。
func (f *fileStorage) Close() error { return nil }

func statObjectFile(path, key string) (Object, error) {
	info, err := os.Stat(path)
	if err != nil {
		return Object{}, fmt.Errorf("storage: stat %s: %w", key, err)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return Object{}, fmt.Errorf("storage: read %s: %w", key, err)
	}
	return Object{Key: key, Size: int64(len(raw)), ETag: md5Hex(raw), UpdatedAt: info.ModTime()}, nil
}

func writeFileAtomic(p string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	tmp := p + ".tmp." + NewID()
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	if err := os.Rename(tmp, p); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return nil
}

func md5Hex(data []byte) string {
	sum := md5.Sum(data)
	return strings.ToUpper(hex.EncodeToString(sum[:]))
}

func normalizeETag(etag string) string {
	return strings.ToUpper(strings.Trim(strings.TrimSpace(etag), `"`))
}
