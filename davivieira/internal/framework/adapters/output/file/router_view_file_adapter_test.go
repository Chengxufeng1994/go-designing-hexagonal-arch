package file_test

import (
	"testing"

	fileadapter "davivieira/internal/framework/adapters/output/file"
)

func TestRouterViewFileAdapterFetchRoutersReturnsSeedData(t *testing.T) {
	adapter := fileadapter.NewRouterViewFileAdapter()

	routers, err := adapter.FetchRouters()
	if err != nil {
		t.Fatalf("FetchRouters() error = %v", err)
	}

	if len(routers) != 3 {
		t.Fatalf("expected 3 routers, got %d", len(routers))
	}

	if routers[0].RouterID.String() != "router-01" {
		t.Fatalf("expected first RouterID router-01, got %q", routers[0].RouterID.String())
	}

	if string(routers[1].RouterType) != "CORE" {
		t.Fatalf("expected second RouterType CORE, got %q", string(routers[1].RouterType))
	}
}
