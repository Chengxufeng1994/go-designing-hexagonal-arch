package stdin

import (
	"davivieira/internal/application/usecases"
	"davivieira/internal/domain/entity"
	"davivieira/internal/domain/valueobject"
)

type RouterViewCLIAdapter struct {
	routerViewUseCase usecases.RouterViewUseCase
}

func NewRouterViewCLIAdapter(routerViewUseCase usecases.RouterViewUseCase) RouterViewCLIAdapter {
	return RouterViewCLIAdapter{routerViewUseCase: routerViewUseCase}
}

func (a RouterViewCLIAdapter) ObtainRelatedRouters(routerType string) ([]entity.Router, error) {
	normalizedType, err := valueobject.NewRouterType(routerType)
	if err != nil {
		return nil, err
	}

	return a.routerViewUseCase.GetRouters(entity.FilterRouterByType(normalizedType))
}
