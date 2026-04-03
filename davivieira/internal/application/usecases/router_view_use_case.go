package usecases

import "davivieira/internal/domain"

type RouterViewUseCase interface {
	GetRouters(predicate domain.RouterPredicate) ([]domain.Router, error)
}
