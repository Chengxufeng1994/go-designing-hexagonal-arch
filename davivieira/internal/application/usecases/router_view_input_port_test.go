package usecases_test

import (
	"testing"

	inputport "davivieira/internal/application/ports/input"
	"davivieira/internal/application/usecases"
	"davivieira/internal/domain"
)

type stubRouterRepository struct {
	routers []domain.Router
}

func (s *stubRouterRepository) FetchRouters() ([]domain.Router, error) {
	return s.routers, nil
}

func TestRouterViewUseCaseReturnsRoutersFilteredByType(t *testing.T) {
	edgeType, _ := domain.NewRouterType("EDGE")
	coreType, _ := domain.NewRouterType("CORE")
	routerID01, _ := domain.NewRouterID("router-01")
	routerID02, _ := domain.NewRouterID("router-02")
	routerID03, _ := domain.NewRouterID("router-03")

	repository := &stubRouterRepository{}
	repository.routers = []domain.Router{
		{RouterID: routerID01, RouterType: edgeType},
		{RouterID: routerID02, RouterType: coreType},
		{RouterID: routerID03, RouterType: edgeType},
	}
	var useCase usecases.RouterViewUseCase = inputport.NewRouterViewInputPort(repository)

	routers, err := useCase.GetRouters(domain.FilterRouterByType(edgeType))
	if err != nil {
		t.Fatalf("Handle() error = %v", err)
	}

	if len(routers) != 2 {
		t.Fatalf("expected 2 routers, got %d", len(routers))
	}

	if routers[0].RouterID.String() != "router-01" {
		t.Fatalf("expected first RouterID router-01, got %q", routers[0].RouterID.String())
	}

	if routers[1].RouterID.String() != "router-03" {
		t.Fatalf("expected second RouterID router-03, got %q", routers[1].RouterID.String())
	}
}
