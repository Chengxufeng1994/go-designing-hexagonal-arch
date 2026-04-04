package usecases

import (
	"davivieira/internal/domain/entity"
	"davivieira/internal/domain/valueobject"
)

type RouterViewUseCase interface {
	GetRelatedRouters(
		relatedRoutersCommand RelatedRoutersCommand,
	) ([]entity.Router, error)
}

type RelatedRoutersCommand struct {
	routerType valueobject.RouterType
}

func NewRelatedRoutersCommand(routerType string) (RelatedRoutersCommand, error) {
	normalizedType, err := valueobject.NewRouterType(routerType)
	if err != nil {
		return RelatedRoutersCommand{}, err
	}

	return RelatedRoutersCommand{routerType: normalizedType}, nil
}

func (c RelatedRoutersCommand) GetType() valueobject.RouterType {
	return c.routerType
}
