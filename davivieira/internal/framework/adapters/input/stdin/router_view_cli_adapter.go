package stdin

import (
	"davivieira/internal/application/usecases"
	"davivieira/internal/domain/entity"
)

type RouterViewCLIAdapter struct {
	routerViewUseCase usecases.RouterViewUseCase
}

func NewRouterViewCLIAdapter(routerViewUseCase usecases.RouterViewUseCase) RouterViewCLIAdapter {
	return RouterViewCLIAdapter{routerViewUseCase: routerViewUseCase}
}

func (a RouterViewCLIAdapter) ObtainRelatedRouters(routerType string) ([]entity.Router, error) {
	command, err := usecases.NewRelatedRoutersCommand(routerType)
	if err != nil {
		return nil, err
	}

	return a.routerViewUseCase.GetRelatedRouters(command)
}
