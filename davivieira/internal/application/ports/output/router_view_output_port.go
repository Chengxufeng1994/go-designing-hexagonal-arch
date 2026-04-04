package output

import "davivieira/internal/domain/entity"

type RouterViewOutputPort interface {
	FetchRelatedRouters() ([]entity.Router, error)
}
