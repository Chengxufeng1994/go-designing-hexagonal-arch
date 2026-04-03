package file

import "davivieira/internal/domain"

type RouterViewFileAdapter struct {
	routers []domain.Router
}

func NewRouterViewFileAdapter() *RouterViewFileAdapter {
	routerID01, _ := domain.NewRouterID("router-01")
	routerID02, _ := domain.NewRouterID("router-02")
	routerID03, _ := domain.NewRouterID("router-03")
	edgeType, _ := domain.NewRouterType("EDGE")
	coreType, _ := domain.NewRouterType("CORE")

	return &RouterViewFileAdapter{
		routers: []domain.Router{
			{RouterID: routerID01, RouterType: edgeType},
			{RouterID: routerID02, RouterType: coreType},
			{RouterID: routerID03, RouterType: edgeType},
		},
	}
}

func (a *RouterViewFileAdapter) FetchRouters() ([]domain.Router, error) {
	return a.routers, nil
}
