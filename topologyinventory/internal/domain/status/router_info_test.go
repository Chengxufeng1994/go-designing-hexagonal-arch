package status_test

import (
	"testing"

	"topologyinventory/internal/domain/status"
)

func TestRouterInfoGetRouterStatus(t *testing.T) {
	routerInfo := status.RouterInfo{}

	actual := routerInfo.GetRouterStatus()
	expected := "Router with IP(ipAddress=55.0.0.1, protocol=IPV4) is alive!"

	if actual != expected {
		t.Fatalf("expected %q, got %q", expected, actual)
	}
}
