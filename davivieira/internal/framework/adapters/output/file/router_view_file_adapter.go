package file

import (
	"davivieira/internal/domain/entity"
	"davivieira/internal/domain/valueobject"
)

type RouterViewFileAdapter struct {
	routers []entity.Router
}

func NewRouterViewFileAdapter() *RouterViewFileAdapter {
	routerID01, _ := valueobject.NewRouterID("11111111-1111-1111-1111-111111111111")
	routerID02, _ := valueobject.NewRouterID("22222222-2222-2222-2222-222222222222")
	routerID03, _ := valueobject.NewRouterID("33333333-3333-3333-3333-333333333333")
	edgeType, _ := valueobject.NewRouterType("EDGE")
	coreType, _ := valueobject.NewRouterType("CORE")

	return &RouterViewFileAdapter{
		routers: []entity.Router{
			{RouterID: routerID01, RouterType: edgeType},
			{RouterID: routerID02, RouterType: coreType},
			{RouterID: routerID03, RouterType: edgeType},
		},
	}
}

func (a *RouterViewFileAdapter) FetchRouters() ([]entity.Router, error) {
	return a.routers, nil
}
