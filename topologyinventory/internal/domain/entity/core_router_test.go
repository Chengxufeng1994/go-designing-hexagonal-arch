package entity_test

import (
	"errors"
	"testing"

	"topologyinventory/internal/domain/entity"
	"topologyinventory/internal/domain/valueobject"
)

func TestCoreRouterAddRouter(t *testing.T) {
	coreID := entityTestID("11111111-1111-1111-1111-111111111111")
	childID := entityTestID("22222222-2222-2222-2222-222222222222")
	coreIP := entityTestIP()
	coreLocation := entityTestLocation()

	coreRouter := entity.NewCoreRouter(
		coreID,
		entityTestVendor(),
		entityTestModel(),
		coreIP,
		coreLocation,
		map[valueobject.ID]entity.Router{},
	)

	childRouter := entity.NewEdgeRouter(
		childID,
		entityTestVendor(),
		entityTestModel(),
		entityTestOtherIP(),
		coreLocation,
		map[valueobject.ID]entity.Switch{},
	)

	if err := coreRouter.AddRouter(childRouter.Router); err != nil {
		t.Fatalf("AddRouter() error = %v", err)
	}

	if len(coreRouter.GetRouters()) != 1 {
		t.Fatalf("expected 1 router, got %d", len(coreRouter.GetRouters()))
	}
}

func TestCoreRouterAddRouterRejectsDifferentCountryOrSameIP(t *testing.T) {
	coreID := entityTestID("11111111-1111-1111-1111-111111111111")
	coreIP := entityTestIP()
	coreLocation := entityTestLocation()

	tests := []struct {
		name    string
		router  entity.EdgeRouter
		wantErr error
	}{
		{
			name: "rejects different country",
			router: entity.NewEdgeRouter(
				entityTestID("aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa"),
				entityTestVendor(),
				entityTestModel(),
				entityTestOtherIP(),
				entityTestOtherLocation(),
				map[valueobject.ID]entity.Switch{},
			),
			wantErr: entity.ErrRouterCountryMismatch,
		},
		{
			name: "rejects same ip",
			router: entity.NewEdgeRouter(
				entityTestID("bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbbb"),
				entityTestVendor(),
				entityTestModel(),
				coreIP,
				coreLocation,
				map[valueobject.ID]entity.Switch{},
			),
			wantErr: entity.ErrRouterIPConflict,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			coreRouter := entity.NewCoreRouter(
				coreID,
				entityTestVendor(),
				entityTestModel(),
				coreIP,
				coreLocation,
				map[valueobject.ID]entity.Router{},
			)

			err := coreRouter.AddRouter(tt.router.Router)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("expected err %v, got %v", tt.wantErr, err)
			}
		})
	}
}

func TestCoreRouterRemoveRouterRequiresEmptyChildren(t *testing.T) {
	coreID := entityTestID("11111111-1111-1111-1111-111111111111")
	childCoreID := entityTestID("22222222-2222-2222-2222-222222222222")
	childEdgeID := entityTestID("33333333-3333-3333-3333-333333333333")

	parentCore := entity.NewCoreRouter(
		coreID,
		entityTestVendor(),
		entityTestModel(),
		entityTestIP(),
		entityTestLocation(),
		map[valueobject.ID]entity.Router{},
	)

	emptyCoreChild := entity.NewCoreRouter(
		childCoreID,
		entityTestVendor(),
		entityTestModel(),
		entityTestOtherIP(),
		entityTestLocation(),
		map[valueobject.ID]entity.Router{},
	)

	parentCore.Routers[childCoreID] = emptyCoreChild.Router
	removed, err := parentCore.RemoveRouter(emptyCoreChild)
	if err != nil {
		t.Fatalf("RemoveRouter() error = %v", err)
	}

	if removed.ID.String() != childCoreID.String() {
		t.Fatalf("expected removed router %q, got %q", childCoreID.String(), removed.ID.String())
	}

	nonEmptyCoreChild := entity.NewCoreRouter(
		childCoreID,
		entityTestVendor(),
		entityTestModel(),
		entityTestOtherIP(),
		entityTestLocation(),
		map[valueobject.ID]entity.Router{
			entityTestID("44444444-4444-4444-4444-444444444444"): entity.NewRouter(
				entityTestID("44444444-4444-4444-4444-444444444444"),
				entityTestVendor(),
				entityTestModel(),
				mustIP(t, "192.168.0.12"),
				entityTestLocation(),
				valueobject.RouterTypeEdge,
			),
		},
	)

	parentCore.Routers[childCoreID] = nonEmptyCoreChild.Router
	_, err = parentCore.RemoveRouter(nonEmptyCoreChild)
	if !errors.Is(err, entity.ErrRoutersNotEmpty) {
		t.Fatalf("expected err %v, got %v", entity.ErrRoutersNotEmpty, err)
	}

	emptyEdgeChild := entity.NewEdgeRouter(
		childEdgeID,
		entityTestVendor(),
		entityTestModel(),
		mustIP(t, "192.168.0.13"),
		entityTestLocation(),
		map[valueobject.ID]entity.Switch{},
	)

	parentCore.Routers[childEdgeID] = emptyEdgeChild.Router
	_, err = parentCore.RemoveRouter(emptyEdgeChild)
	if err != nil {
		t.Fatalf("RemoveRouter() for empty edge child error = %v", err)
	}

	nonEmptyEdgeChild := entity.NewEdgeRouter(
		childEdgeID,
		entityTestVendor(),
		entityTestModel(),
		mustIP(t, "192.168.0.14"),
		entityTestLocation(),
		map[valueobject.ID]entity.Switch{
			entityTestID("aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa"): entity.NewSwitch(
				entityTestID("aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa"),
				entityTestVendor(),
				entityTestModel(),
				mustIP(t, "192.168.0.15"),
				entityTestLocation(),
				entityTestSwitchType(),
				nil,
			),
		},
	)

	parentCore.Routers[childEdgeID] = nonEmptyEdgeChild.Router
	_, err = parentCore.RemoveRouter(nonEmptyEdgeChild)
	if !errors.Is(err, entity.ErrSwitchesNotEmpty) {
		t.Fatalf("expected err %v, got %v", entity.ErrSwitchesNotEmpty, err)
	}
}

func mustIP(t interface {
	Helper()
	Fatalf(string, ...any)
}, value string) valueobject.IP {
	t.Helper()
	ip, err := valueobject.NewIP(value)
	if err != nil {
		t.Fatalf("NewIP() error = %v", err)
	}

	return ip
}
