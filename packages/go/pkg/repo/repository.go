// Package repo 提供基于 storage 的泛型仓储：把 JSON 编解码与集合读写沉下来，
// 让各 provider 的领域类型不再各写一套 List/Get/Create/Update/Delete。
package repo

// Repository 是仓储的统一形状，crud 处理器照此挂载。
type Repository[T any] interface {
	List() ([]*T, error)
	Get(id string) (*T, error)
	Create(v *T) (*T, error)
	Update(id string, v *T) (*T, error)
	Delete(id string) error
}
