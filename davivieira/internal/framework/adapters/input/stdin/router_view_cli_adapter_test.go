package stdin_test

import (
	"testing"

	"davivieira/internal/domain"
	adapterinput "davivieira/internal/framework/adapters/input/stdin"
)

type stubRouterViewUseCase struct {
	captured domain.RouterPredicate
	routers  []domain.Router
}

func (s *stubRouterViewUseCase) GetRouters(
	command domain.RouterPredicate,
) ([]domain.Router, error) {
	s.captured = command
	return s.routers, nil
}

func TestCLIExecuteDelegatesToInputPort(t *testing.T) {
	routerID, _ := domain.NewRouterID("router-01")
	routerType, _ := domain.NewRouterType("EDGE")

	useCase := &stubRouterViewUseCase{
		routers: []domain.Router{{RouterID: routerID, RouterType: routerType}},
	}
	cli := adapterinput.NewRouterViewCLIAdapter(useCase)

	routers, err := cli.ObtainRelatedRouters("edge")
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}

	if !useCase.captured(domain.Router{RouterID: routerID, RouterType: routerType}) {
		t.Fatalf("expected captured predicate to match EDGE router")
	}

	if len(routers) != 1 {
		t.Fatalf("expected 1 router, got %d", len(routers))
	}
}
