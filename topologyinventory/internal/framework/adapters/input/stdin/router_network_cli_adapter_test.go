package stdin_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"topologyinventory/internal/domain/entity"
	"topologyinventory/internal/domain/valueobject"
	adapterinput "topologyinventory/internal/framework/adapters/input/stdin"
)

type stubRouterNetworkUseCase struct {
	capturedRouterID valueobject.ID
	capturedNetwork  valueobject.Network
	router           entity.EdgeRouter
	err              error
}

func (s *stubRouterNetworkUseCase) AddNetworkToRouter(
	routerID valueobject.ID,
	network valueobject.Network,
) (entity.EdgeRouter, error) {
	s.capturedRouterID = routerID
	s.capturedNetwork = network
	return s.router, s.err
}

func (s *stubRouterNetworkUseCase) GetRouter(
	routerID valueobject.ID,
) (entity.EdgeRouter, error) {
	s.capturedRouterID = routerID
	return s.router, s.err
}

func TestRouterNetworkCLIAdapter(t *testing.T) {
	tests := []struct {
		name         string
		input        string
		wantErr      error
		wantErrText  string
		wantRouterID string
		wantAddress  string
		wantCIDR     int
		wantOutput   bool
	}{
		{
			name:         "delegates parsed values to use case",
			input:        "11111111-1111-1111-1111-111111111111\n10.0.1.0\nbranch\n24\n",
			wantRouterID: "11111111-1111-1111-1111-111111111111",
			wantAddress:  "10.0.1.0",
			wantCIDR:     24,
			wantOutput:   true,
		},
		{
			name:    "returns invalid router id",
			input:   "bad-router-id\n10.0.1.0\nbranch\n24\n",
			wantErr: valueobject.ErrInvalidID,
		},
		{
			name:    "returns invalid ip",
			input:   "11111111-1111-1111-1111-111111111111\n\nbranch\n24\n",
			wantErr: valueobject.ErrEmptyIPAddress,
		},
		{
			name:    "returns invalid cidr",
			input:   "11111111-1111-1111-1111-111111111111\n10.0.1.0\nbranch\n33\n",
			wantErr: valueobject.ErrInvalidCIDR,
		},
		{
			name:        "returns invalid cidr text",
			input:       "11111111-1111-1111-1111-111111111111\n10.0.1.0\nbranch\nbad\n",
			wantErrText: "invalid cidr:",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			useCase := &stubRouterNetworkUseCase{}
			cli := adapterinput.NewRouterNetworkCLIAdapter(useCase)
			input := bytes.NewBufferString(tt.input)
			output := &bytes.Buffer{}

			_, err := cli.HandleAddNetwork(input, output)
			if tt.wantErrText != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErrText) {
					t.Fatalf("expected err containing %q, got %v", tt.wantErrText, err)
				}
				return
			}

			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("expected err %v, got %v", tt.wantErr, err)
			}

			if tt.wantErr != nil {
				return
			}

			if useCase.capturedRouterID.String() != tt.wantRouterID {
				t.Fatalf(
					"expected router id %q, got %q",
					tt.wantRouterID,
					useCase.capturedRouterID.String(),
				)
			}

			if useCase.capturedNetwork.NetworkAddress.Value() != tt.wantAddress {
				t.Fatalf(
					"expected address %q, got %q",
					tt.wantAddress,
					useCase.capturedNetwork.NetworkAddress.Value(),
				)
			}

			if useCase.capturedNetwork.NetworkCidr != tt.wantCIDR {
				t.Fatalf(
					"expected cidr %d, got %d",
					tt.wantCIDR,
					useCase.capturedNetwork.NetworkCidr,
				)
			}

			if !tt.wantOutput {
				return
			}

			var response struct {
				RouterID string `json:"routerId"`
			}
			if err := json.Unmarshal(lastJSONLine(output.Bytes()), &response); err != nil {
				t.Fatalf("Unmarshal() error = %v", err)
			}

			if response.RouterID == "" {
				t.Fatalf("expected router json output")
			}
		})
	}
}

func lastJSONLine(output []byte) []byte {
	lines := bytes.Split(bytes.TrimSpace(output), []byte("\n"))
	return lines[len(lines)-1]
}
