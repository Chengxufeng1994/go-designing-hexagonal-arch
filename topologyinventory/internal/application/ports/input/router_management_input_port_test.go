package input_test

import (
	"testing"

	inputport "topologyinventory/internal/application/ports/input"
	"topologyinventory/internal/domain/inventorycore/entity"
	"topologyinventory/internal/domain/valueobject"
)

// fakeRouterOutputPort is an in-memory stub for RouterManagementOutputPort.
type fakeRouterOutputPort struct {
	routers map[string]entity.RouterBase
	cores   map[string]entity.CoreRouter
	edges   map[string]entity.EdgeRouter
	removed []string
}

func newFakeRouterOutputPort() *fakeRouterOutputPort {
	return &fakeRouterOutputPort{
		routers: make(map[string]entity.RouterBase),
		cores:   make(map[string]entity.CoreRouter),
		edges:   make(map[string]entity.EdgeRouter),
	}
}

func (f *fakeRouterOutputPort) RetrieveRouter(id valueobject.ID) (entity.Router, error) {
	if r, ok := f.cores[id.String()]; ok {
		return r, nil
	}
	if r, ok := f.edges[id.String()]; ok {
		return r, nil
	}
	if r, ok := f.routers[id.String()]; ok {
		return r, nil
	}
	return nil, nil
}

func (f *fakeRouterOutputPort) RemoveRouter(id valueobject.ID) (entity.Router, error) {
	f.removed = append(f.removed, id.String())
	return f.RetrieveRouter(id)
}

func (f *fakeRouterOutputPort) PersistRouter(router entity.Router) (entity.Router, error) {
	switch r := router.(type) {
	case entity.CoreRouter:
		f.cores[r.ID.String()] = r
	case entity.EdgeRouter:
		f.edges[r.ID.String()] = r
	case entity.RouterBase:
		f.routers[r.ID.String()] = r
	}
	return router, nil
}

func TestRouterManagementInputPortCreateRouter(t *testing.T) {
	port := inputport.NewRouterManagementInputPort(newFakeRouterOutputPort())
	id := mustInputID(t, "11111111-1111-1111-1111-111111111111")

	router, err := port.CreateRouter(
		id,
		inputTestVendor(),
		inputTestModel(),
		inputTestIP(),
		inputTestLocation(),
		valueobject.RouterTypeCore,
	)
	if err != nil {
		t.Fatalf("CreateRouter() error = %v", err)
	}

	if router.GetID() != id {
		t.Fatalf("expected id %s, got %s", id, router.GetID())
	}
}

func TestRouterManagementInputPortRemoveRouter(t *testing.T) {
	fake := newFakeRouterOutputPort()
	port := inputport.NewRouterManagementInputPort(fake)
	id := mustInputID(t, "11111111-1111-1111-1111-111111111111")
	fake.routers[id.String()] = entity.NewRouter(
		id,
		inputTestVendor(),
		inputTestModel(),
		inputTestIP(),
		inputTestLocation(),
		valueobject.RouterTypeCore,
	)
	removed, err := port.RemoveRouter(id)
	if err != nil {
		t.Fatalf("RemoveRouter() error = %v", err)
	}

	if len(fake.removed) != 1 || fake.removed[0] != id.String() {
		t.Fatalf("expected removed router %s", id)
	}
	if removed == nil {
		t.Fatal("expected removed router to be returned")
	}
}

func TestRouterManagementInputPortAddAndRemoveRouterFromCoreRouter(t *testing.T) {
	port := inputport.NewRouterManagementInputPort(newFakeRouterOutputPort())
	coreID := mustInputID(t, "11111111-1111-1111-1111-111111111111")
	edgeID := mustInputID(t, "22222222-2222-2222-2222-222222222222")
	edgeIP, _ := valueobject.NewIP("10.0.0.1")

	coreRouter := entity.NewCoreRouter(
		coreID,
		inputTestVendor(),
		inputTestModel(),
		inputTestIP(),
		inputTestLocation(),
		nil,
	)
	edgeRouter := entity.NewEdgeRouter(
		edgeID,
		inputTestVendor(),
		inputTestModel(),
		edgeIP,
		inputTestLocation(),
		nil,
	)

	updatedCore, err := port.AddRouterToCoreRouter(edgeRouter.RouterBase, coreRouter)
	if err != nil {
		t.Fatalf("AddRouterToCoreRouter() error = %v", err)
	}

	if len(updatedCore.Routers) != 1 {
		t.Fatalf("expected 1 router in core, got %d", len(updatedCore.Routers))
	}

	_, err = port.RemoveRouterFromCoreRouter(edgeRouter.RouterBase, updatedCore)
	if err != nil {
		t.Fatalf("RemoveRouterFromCoreRouter() error = %v", err)
	}
}

func TestRouterManagementInputPortChangeLocation(t *testing.T) {
	fake := newFakeRouterOutputPort()
	port := inputport.NewRouterManagementInputPort(fake)

	routerID := mustInputID(t, "33333333-3333-3333-3333-333333333333")
	router := entity.NewCoreRouter(
		routerID,
		inputTestVendor(),
		inputTestModel(),
		inputTestIP(),
		inputTestLocation(),
		nil,
	)
	fake.cores[routerID.String()] = router

	updatedRouter, err := port.ChangeLocation(
		router,
		valueobject.NewLocation("street", "Berlin", "BE", 10115, "Germany", 1, 1),
	)
	if err != nil {
		t.Fatalf("ChangeLocation() error = %v", err)
	}

	coreRouter, ok := updatedRouter.(entity.CoreRouter)
	if !ok {
		t.Fatalf("expected CoreRouter, got %T", updatedRouter)
	}

	if coreRouter.Location.Country != "Germany" {
		t.Fatalf("expected persisted country Germany, got %q", coreRouter.Location.Country)
	}
}

func TestRouterManagementInputPortGetRouterStatus(t *testing.T) {
	port := inputport.NewRouterManagementInputPort(newFakeRouterOutputPort())

	actual := port.GetRouterStatus()
	expected := "Router with IP(ipAddress=55.0.0.1, protocol=IPV4) is alive!"

	if actual != expected {
		t.Fatalf("expected %q, got %q", expected, actual)
	}
}
