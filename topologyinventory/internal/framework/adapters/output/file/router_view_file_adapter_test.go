package file_test

import (
	"testing"

	"topologyinventory/internal/domain/entity"
	fileadapter "topologyinventory/internal/framework/adapters/output/file"
)

func TestRouterViewFileAdapter(t *testing.T) {
	tests := []struct {
		name           string
		wantLen        int
		wantFirstID    string
		wantSecondType string
	}{
		{
			name:           "fetch routers returns routers from testdata",
			wantLen:        3,
			wantFirstID:    "ca23800e-9b5a-11eb-a8b3-0242ac130003",
			wantSecondType: "EDGE",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			adapter := fileadapter.NewRouterViewFileAdapter()

			routers, err := adapter.FetchRelatedRouters()
			if err != nil {
				t.Fatalf("FetchRelatedRouters() error = %v", err)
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

func TestRouterViewFileAdapterSingleton(t *testing.T) {
	first := fileadapter.NewRouterViewFileAdapter()
	second := fileadapter.NewRouterViewFileAdapter()

	if first != second {
		t.Fatalf("expected singleton instance, got %p and %p", first, second)
	}
}
