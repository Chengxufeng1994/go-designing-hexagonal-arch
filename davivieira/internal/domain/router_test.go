package domain_test

import (
	"testing"

	"davivieira/internal/domain"
)

func TestNewRouterCreatesARouter(t *testing.T) {
	router, err := domain.NewRouter("router-01", "edge")
	if err != nil {
		t.Fatalf("NewRouter() error = %v", err)
	}

	if router.RouterID.String() != "router-01" {
		t.Fatalf("expected RouterID router-01, got %q", router.RouterID.String())
	}

	if string(router.RouterType) != "EDGE" {
		t.Fatalf("expected RouterType EDGE, got %q", string(router.RouterType))
	}
}

func TestNewRouterRejectsMissingFields(t *testing.T) {
	_, err := domain.NewRouter("", "")
	if err != domain.ErrInvalidRouterID {
		t.Fatalf("expected ErrInvalidRouterID, got %v", err)
	}
}

func TestNewRouterTypeRejectsInvalidValue(t *testing.T) {
	_, err := domain.NewRouterType("invalid")
	if err != domain.ErrInvalidRouterType {
		t.Fatalf("expected ErrInvalidRouterType, got %v", err)
	}
}

func TestFilterByTypeReturnsMatchingRouters(t *testing.T) {
	edgeType, _ := domain.NewRouterType("EDGE")
	coreType, _ := domain.NewRouterType("CORE")
	routerID01, _ := domain.NewRouterID("router-01")
	routerID02, _ := domain.NewRouterID("router-02")
	routerID03, _ := domain.NewRouterID("router-03")

	routers := []domain.Router{
		{RouterID: routerID01, RouterType: edgeType},
		{RouterID: routerID02, RouterType: coreType},
		{RouterID: routerID03, RouterType: edgeType},
	}

	filtered := domain.RetrieveRouter(routers, domain.FilterRouterByType(edgeType))

	if len(filtered) != 2 {
		t.Fatalf("expected 2 routers, got %d", len(filtered))
	}

	if filtered[0].RouterID.String() != "router-01" {
		t.Fatalf("expected first RouterID router-01, got %q", filtered[0].RouterID.String())
	}

	if filtered[1].RouterID.String() != "router-03" {
		t.Fatalf("expected second RouterID router-03, got %q", filtered[1].RouterID.String())
	}
}

func TestRetrieveRouterReturnsMatchingRouters(t *testing.T) {
	edgeType, _ := domain.NewRouterType("EDGE")
	coreType, _ := domain.NewRouterType("CORE")
	routerID01, _ := domain.NewRouterID("router-01")
	routerID02, _ := domain.NewRouterID("router-02")
	routerID03, _ := domain.NewRouterID("router-03")

	routers := []domain.Router{
		{RouterID: routerID01, RouterType: edgeType},
		{RouterID: routerID02, RouterType: coreType},
		{RouterID: routerID03, RouterType: edgeType},
	}

	retrieved := domain.RetrieveRouter(routers, func(router domain.Router) bool {
		return router.RouterType == edgeType
	})

	if len(retrieved) != 2 {
		t.Fatalf("expected 2 routers, got %d", len(retrieved))
	}

	if retrieved[0].RouterID.String() != "router-01" {
		t.Fatalf("expected first RouterID router-01, got %q", retrieved[0].RouterID.String())
	}

	if retrieved[1].RouterID.String() != "router-03" {
		t.Fatalf("expected second RouterID router-03, got %q", retrieved[1].RouterID.String())
	}
}
