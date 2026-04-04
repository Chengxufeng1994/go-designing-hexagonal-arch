package usecases

import (
	"davivieira/internal/domain/entity"
)

type RouterViewUseCase interface {
	GetRouters(
		predicate entity.RouterPredicate,
	) ([]entity.Router, error)
}
