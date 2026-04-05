package stdin_test

import (
	"testing"

	"topologyinventory/internal/application/usecases"
	"topologyinventory/internal/domain/entity"
	"topologyinventory/internal/domain/valueobject"
	adapterinput "topologyinventory/internal/framework/adapters/input/stdin"
)

type stubRouterViewUseCase struct {
	captured usecases.RelatedRoutersCommand
	routers  []entity.Router
}

func (s *stubRouterViewUseCase) GetRelatedRouters(
	command usecases.RelatedRoutersCommand,
) ([]entity.Router, error) {
	s.captured = command
	return s.routers, nil
}

func TestRouterViewCLIAdapter(t *testing.T) {
	tests := []struct {
		name      string
		inputType string
		wantLen   int
	}{
		{
			name:      "execute delegates to input port",
			inputType: "edge",
			wantLen:   1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			routerID, _ := valueobject.NewID("11111111-1111-1111-1111-111111111111")
			router := entity.NewEdgeRouter(
				routerID,
				stdinTestVendor(),
				stdinTestModel(),
				stdinTestIP(),
				stdinTestLocation(),
				map[valueobject.ID]entity.Switch{},
			)

			useCase := &stubRouterViewUseCase{
				routers: []entity.Router{router.Router},
			}
			cli := adapterinput.NewRouterViewCLIAdapter(useCase)

			routers, err := cli.ObtainRelatedRouters(tt.inputType)
			if err != nil {
				t.Fatalf("Execute() error = %v", err)
			}

			if useCase.captured.GetType() != router.RouterType {
				t.Fatalf("expected captured router type %q, got %q", router.RouterType, useCase.captured.GetType())
			}

			if len(routers) != tt.wantLen {
				t.Fatalf("expected %d router, got %d", tt.wantLen, len(routers))
			}
		})
	}
}
