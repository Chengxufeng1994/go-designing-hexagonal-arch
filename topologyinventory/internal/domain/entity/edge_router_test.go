package entity_test

import (
	"errors"
	"testing"

	"topologyinventory/internal/domain/entity"
	"topologyinventory/internal/domain/valueobject"
)

func TestEdgeRouterAddSwitch(t *testing.T) {
	routerID := entityTestID("11111111-1111-1111-1111-111111111111")
	routerIP := entityTestIP()
	routerLocation := entityTestLocation()
	switchID := entityTestID("aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa")

	edgeRouter := entity.NewEdgeRouter(
		routerID,
		entityTestVendor(),
		entityTestModel(),
		routerIP,
		routerLocation,
		map[valueobject.ID]entity.Switch{},
	)

	networkSwitch := entity.NewSwitch(
		switchID,
		entityTestVendor(),
		entityTestModel(),
		entityTestOtherIP(),
		routerLocation,
		entityTestSwitchType(),
		nil,
	)

	if err := edgeRouter.AddSwitch(networkSwitch); err != nil {
		t.Fatalf("AddSwitch() error = %v", err)
	}

	if len(edgeRouter.GetSwitches()) != 1 {
		t.Fatalf("expected 1 switch, got %d", len(edgeRouter.GetSwitches()))
	}
}

func TestEdgeRouterAddSwitchRejectsDifferentCountryOrSameIP(t *testing.T) {
	routerID := entityTestID("11111111-1111-1111-1111-111111111111")
	routerIP := entityTestIP()
	routerLocation := entityTestLocation()

	tests := []struct {
		name    string
		sw      entity.Switch
		wantErr error
	}{
		{
			name: "rejects different country",
			sw: entity.NewSwitch(
				entityTestID("aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa"),
				entityTestVendor(),
				entityTestModel(),
				entityTestOtherIP(),
				entityTestOtherLocation(),
				entityTestSwitchType(),
				nil,
			),
			wantErr: entity.ErrSwitchCountryMismatch,
		},
		{
			name: "rejects same ip",
			sw: entity.NewSwitch(
				entityTestID("bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbbb"),
				entityTestVendor(),
				entityTestModel(),
				routerIP,
				routerLocation,
				entityTestSwitchType(),
				nil,
			),
			wantErr: entity.ErrSwitchIPConflict,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			edgeRouter := entity.NewEdgeRouter(
				routerID,
				entityTestVendor(),
				entityTestModel(),
				routerIP,
				routerLocation,
				map[valueobject.ID]entity.Switch{},
			)

			err := edgeRouter.AddSwitch(tt.sw)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("expected err %v, got %v", tt.wantErr, err)
			}
		})
	}
}

func TestEdgeRouterRemoveSwitchRequiresEmptyNetworks(t *testing.T) {
	routerID := entityTestID("11111111-1111-1111-1111-111111111111")
	routerIP := entityTestIP()
	routerLocation := entityTestLocation()
	switchID := entityTestID("aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa")
	network := mustEntityNetwork(t, "10.0.0.0", "backbone", 24)

	emptySwitch := entity.NewSwitch(
		switchID,
		entityTestVendor(),
		entityTestModel(),
		entityTestOtherIP(),
		routerLocation,
		entityTestSwitchType(),
		nil,
	)

	edgeRouter := entity.NewEdgeRouter(
		routerID,
		entityTestVendor(),
		entityTestModel(),
		routerIP,
		routerLocation,
		map[valueobject.ID]entity.Switch{switchID: emptySwitch},
	)

	removed, err := edgeRouter.RemoveSwitch(emptySwitch)
	if err != nil {
		t.Fatalf("RemoveSwitch() error = %v", err)
	}

	if removed.ID.String() != switchID.String() {
		t.Fatalf("expected removed switch %q, got %q", switchID.String(), removed.ID.String())
	}

	nonEmptySwitch := entity.NewSwitch(
		switchID,
		entityTestVendor(),
		entityTestModel(),
		entityTestOtherIP(),
		routerLocation,
		entityTestSwitchType(),
		[]valueobject.Network{network},
	)

	edgeRouter = entity.NewEdgeRouter(
		routerID,
		entityTestVendor(),
		entityTestModel(),
		routerIP,
		routerLocation,
		map[valueobject.ID]entity.Switch{switchID: nonEmptySwitch},
	)

	_, err = edgeRouter.RemoveSwitch(nonEmptySwitch)
	if !errors.Is(err, entity.ErrSwitchNetworksNotEmpty) {
		t.Fatalf("expected err %v, got %v", entity.ErrSwitchNetworksNotEmpty, err)
	}
}
