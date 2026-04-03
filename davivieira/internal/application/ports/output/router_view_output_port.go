package output

import "davivieira/internal/domain"

type RouterViewOutputPort interface {
	FetchRouters() ([]domain.Router, error)
}
