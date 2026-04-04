package entity_test

import (
	"strings"
	"testing"

	"topologyinventory/internal/domain/entity"
	"topologyinventory/internal/domain/valueobject"
)

func TestRouterString(t *testing.T) {
	tests := []struct {
		name             string
		routerTypeValue  string
		routerIDValue    string
		wantTypeFragment string
		wantIDFragment   string
	}{
		{
			name:             "includes key fields",
			routerTypeValue:  "EDGE",
			routerIDValue:    "11111111-1111-1111-1111-111111111111",
			wantTypeFragment: "routerType = RouterType {",
			wantIDFragment:   "routerId = 11111111-1111-1111-1111-111111111111",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			routerType, _ := valueobject.NewRouterType(tt.routerTypeValue)
			routerID, _ := valueobject.NewRouterID(tt.routerIDValue)
			router := entity.NewRouter(routerType, routerID)

			rendered := router.String()

			if !strings.Contains(rendered, tt.wantTypeFragment) {
				t.Fatalf("expected routerType in string, got %q", rendered)
			}

			if !strings.Contains(rendered, tt.wantIDFragment) {
				t.Fatalf("expected routerId in string, got %q", rendered)
			}
		})
	}
}
