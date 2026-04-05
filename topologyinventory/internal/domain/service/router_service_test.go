package service_test

import (
	"testing"

	"topologyinventory/internal/domain/entity"
	"topologyinventory/internal/domain/service"
	"topologyinventory/internal/domain/valueobject"
)

func TestFilterAndRetrieveRouters(t *testing.T) {
	edgeType, _ := valueobject.NewRouterType("EDGE")
	coreType, _ := valueobject.NewRouterType("CORE")

	routerID1, _ := valueobject.NewID("11111111-1111-1111-1111-111111111111")
	routerID2, _ := valueobject.NewID("22222222-2222-2222-2222-222222222222")

	routers := []entity.Router{
		entity.NewRouter(
			routerID1,
			serviceTestVendor(),
			serviceTestModel(),
			serviceTestIP(),
			serviceTestLocation(),
			edgeType,
		),
		entity.NewRouter(
			routerID2,
			serviceTestVendor(),
			serviceTestModel(),
			serviceTestIP(),
			serviceTestLocation(),
			coreType,
		),
	}

	retrieved := service.FilterAndRetrieveRouters(
		routers,
		entity.GetRouterTypePredicate(edgeType),
	)

	if len(retrieved) != 1 {
		t.Fatalf("expected 1 router, got %d", len(retrieved))
	}

	if retrieved[0].ID != routerID1 {
		t.Fatalf("expected router %s, got %s", routerID1.String(), retrieved[0].ID.String())
	}
}

func TestFindRouterByID(t *testing.T) {
	routerID1, _ := valueobject.NewID("11111111-1111-1111-1111-111111111111")
	routerID2, _ := valueobject.NewID("22222222-2222-2222-2222-222222222222")
	missingID, _ := valueobject.NewID("33333333-3333-3333-3333-333333333333")

	edgeType, _ := valueobject.NewRouterType("EDGE")
	coreType, _ := valueobject.NewRouterType("CORE")

	routers := map[valueobject.ID]entity.Router{
		routerID1: entity.NewRouter(
			routerID1,
			serviceTestVendor(),
			serviceTestModel(),
			serviceTestIP(),
			serviceTestLocation(),
			edgeType,
		),
		routerID2: entity.NewRouter(
			routerID2,
			serviceTestVendor(),
			serviceTestModel(),
			serviceTestIP(),
			serviceTestLocation(),
			coreType,
		),
	}

	router, ok := service.FindRouterByID(routers, routerID2)
	if !ok {
		t.Fatalf("expected router to be found")
	}

	if router.ID != routerID2 {
		t.Fatalf("expected router %s, got %s", routerID2.String(), router.ID.String())
	}

	_, ok = service.FindRouterByID(routers, missingID)
	if ok {
		t.Fatalf("expected missing router lookup to fail")
	}
}
