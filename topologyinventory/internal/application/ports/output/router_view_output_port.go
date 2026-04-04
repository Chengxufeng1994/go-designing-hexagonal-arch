package output

import "topologyinventory/internal/domain/entity"

type RouterViewOutputPort interface {
	FetchRelatedRouters() ([]entity.Router, error)
}
