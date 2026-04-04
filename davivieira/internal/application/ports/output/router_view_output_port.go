package output

import "davivieira/internal/domain/entity"

type RouterViewOutputPort interface {
	FetchRouters() ([]entity.Router, error)
}
