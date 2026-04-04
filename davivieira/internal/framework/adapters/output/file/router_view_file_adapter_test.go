package file_test

import (
	"testing"

	"davivieira/internal/domain/entity"
	fileadapter "davivieira/internal/framework/adapters/output/file"
)

func TestRouterViewFileAdapter(t *testing.T) {
	tests := []struct {
		name           string
		wantLen        int
		wantFirstID    string
		wantSecondType string
	}{
		{
			name:           "fetch routers returns seed data",
			wantLen:        3,
			wantFirstID:    "11111111-1111-1111-1111-111111111111",
			wantSecondType: "CORE",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			adapter := fileadapter.NewRouterViewFileAdapter()

			routers, err := adapter.FetchRouters()
			if err != nil {
				t.Fatalf("FetchRouters() error = %v", err)
			}

			if len(routers) != tt.wantLen {
				t.Fatalf("expected %d routers, got %d", tt.wantLen, len(routers))
			}

			var _ []entity.Router = routers

			if routers[0].RouterID.String() != tt.wantFirstID {
				t.Fatalf("unexpected first RouterID %q", routers[0].RouterID.String())
			}

			if routers[1].RouterType.Value() != tt.wantSecondType {
				t.Fatalf(
					"expected second RouterType %s, got %q",
					tt.wantSecondType,
					routers[1].RouterType.Value(),
				)
			}
		})
	}
}
