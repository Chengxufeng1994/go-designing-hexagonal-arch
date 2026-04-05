package input

import (
	"errors"
	"testing"

	outputport "topologyinventory/internal/application/ports/output"
	"topologyinventory/internal/application/usecases"
	"topologyinventory/internal/domain/entity"
	"topologyinventory/internal/domain/valueobject"
)

type stubRouterViewOutputPort struct {
	routers []entity.Router
	err     error
}

var _ outputport.RouterViewOutputPort = (*stubRouterViewOutputPort)(nil)

func (s *stubRouterViewOutputPort) FetchRelatedRouters() ([]entity.Router, error) {
	return s.routers, s.err
}

func TestRouterViewInputPortGetRelatedRouters(t *testing.T) {
	routerID1, _ := valueobject.NewID("11111111-1111-1111-1111-111111111111")
	routerID2, _ := valueobject.NewID("22222222-2222-2222-2222-222222222222")
	edgeType, _ := valueobject.NewRouterType("EDGE")
	coreType, _ := valueobject.NewRouterType("CORE")

	command, err := usecases.NewRelatedRoutersCommand("edge")
	if err != nil {
		t.Fatalf("NewRelatedRoutersCommand() error = %v", err)
	}

	useCase := NewRouterViewInputPort(&stubRouterViewOutputPort{
		routers: []entity.Router{
			entity.NewRouter(routerID1, inputTestVendor(), inputTestModel(), inputTestIP(), inputTestLocation(), edgeType),
			entity.NewRouter(routerID2, inputTestVendor(), inputTestModel(), inputTestIP(), inputTestLocation(), coreType),
		},
	})

	routers, err := useCase.GetRelatedRouters(command)
	if err != nil {
		t.Fatalf("GetRelatedRouters() error = %v", err)
	}

	if len(routers) != 1 {
		t.Fatalf("expected 1 router, got %d", len(routers))
	}

	if routers[0].ID.String() != routerID1.String() {
		t.Fatalf("expected router id %q, got %q", routerID1.String(), routers[0].ID.String())
	}
}

func TestRouterViewInputPortGetRelatedRoutersFetchError(t *testing.T) {
	command, err := usecases.NewRelatedRoutersCommand("edge")
	if err != nil {
		t.Fatalf("NewRelatedRoutersCommand() error = %v", err)
	}

	wantErr := errors.New("fetch failed")
	useCase := NewRouterViewInputPort(&stubRouterViewOutputPort{err: wantErr})

	routers, err := useCase.GetRelatedRouters(command)
	if !errors.Is(err, wantErr) {
		t.Fatalf("expected err %v, got %v", wantErr, err)
	}

	if routers != nil {
		t.Fatalf("expected nil routers, got %v", routers)
	}
}
