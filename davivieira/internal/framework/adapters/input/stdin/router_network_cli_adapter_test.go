package stdin_test

import (
	"errors"
	"testing"

	"davivieira/internal/domain/entity"
	"davivieira/internal/domain/valueobject"
	adapterinput "davivieira/internal/framework/adapters/input/stdin"
)

type stubRouterNetworkUseCase struct {
	capturedRouterID valueobject.RouterID
	capturedNetwork  valueobject.Network
	router           entity.Router
	err              error
}

func (s *stubRouterNetworkUseCase) AddNetworkToRouter(
	routerID valueobject.RouterID,
	network valueobject.Network,
) (entity.Router, error) {
	s.capturedRouterID = routerID
	s.capturedNetwork = network
	return s.router, s.err
}

func TestRouterNetworkCLIAdapter(t *testing.T) {
	tests := []struct {
		name         string
		routerID     string
		address      string
		networkName  string
		cidr         int
		wantErr      error
		wantRouterID string
		wantAddress  string
		wantCIDR     int
	}{
		{
			name:         "delegates parsed values to use case",
			routerID:     "11111111-1111-1111-1111-111111111111",
			address:      "10.0.1.0",
			networkName:  "branch",
			cidr:         24,
			wantRouterID: "11111111-1111-1111-1111-111111111111",
			wantAddress:  "10.0.1.0",
			wantCIDR:     24,
		},
		{
			name:     "returns invalid router id",
			routerID: "bad-router-id",
			address:  "10.0.1.0",
			cidr:     24,
			wantErr:  valueobject.ErrInvalidRouterID,
		},
		{
			name:     "returns invalid ip",
			routerID: "11111111-1111-1111-1111-111111111111",
			address:  "",
			cidr:     24,
			wantErr:  valueobject.ErrInvalidIP,
		},
		{
			name:     "returns invalid cidr",
			routerID: "11111111-1111-1111-1111-111111111111",
			address:  "10.0.1.0",
			cidr:     33,
			wantErr:  valueobject.ErrInvalidCIDR,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			useCase := &stubRouterNetworkUseCase{}
			cli := adapterinput.NewRouterNetworkCLIAdapter(useCase)

			_, err := cli.AddNetwork(tt.routerID, tt.address, tt.networkName, tt.cidr)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("expected err %v, got %v", tt.wantErr, err)
			}

			if tt.wantErr != nil {
				return
			}

			if useCase.capturedRouterID.String() != tt.wantRouterID {
				t.Fatalf("expected router id %q, got %q", tt.wantRouterID, useCase.capturedRouterID.String())
			}

			if useCase.capturedNetwork.Address.Value() != tt.wantAddress {
				t.Fatalf("expected address %q, got %q", tt.wantAddress, useCase.capturedNetwork.Address.Value())
			}

			if useCase.capturedNetwork.Cidr != tt.wantCIDR {
				t.Fatalf("expected cidr %d, got %d", tt.wantCIDR, useCase.capturedNetwork.Cidr)
			}
		})
	}
}
