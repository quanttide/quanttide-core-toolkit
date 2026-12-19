// Package repo 提供基于 storage 的泛型仓储：把 JSON 编解码与集合读写沉下来，
// 让各 provider 的领域类型不再各写一套 List/Get/Create/Update/Delete。
package repo

// Storage 是 Collection 所需的最小集存储接口；core storage.Storage 满足它，
// 各服务可用自己的持久化适配器实现（如保留旧快照格式）。
type Storage interface {
	List(collection string) ([]byte, error)
	Get(collection, id string) ([]byte, error)
	Put(collection, id string, data []byte) error
	Delete(collection, id string) error
}

// Repository 是仓储的统一形状，crud 处理器照此挂载。
type Repository[T any] interface {
	List() ([]*T, error)
	Get(id string) (*T, error)
	Create(v *T) (*T, error)
	Update(id string, v *T) (*T, error)
	Delete(id string) error
}
