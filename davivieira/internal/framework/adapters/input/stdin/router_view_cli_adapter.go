package stdin

import (
	"davivieira/internal/application/usecases"
	"davivieira/internal/domain"
)

type RouterViewCLIAdapter struct {
	routerViewUseCase usecases.RouterViewUseCase
}

func NewRouterViewCLIAdapter(routerViewUseCase usecases.RouterViewUseCase) RouterViewCLIAdapter {
	return RouterViewCLIAdapter{routerViewUseCase: routerViewUseCase}
}

func (a RouterViewCLIAdapter) ObtainRelatedRouters(routerType string) ([]domain.Router, error) {
	normalizedType, err := domain.NewRouterType(routerType)
	if err != nil {
		return nil, err
	}

	return a.routerViewUseCase.GetRouters(domain.FilterRouterByType(normalizedType))
}
