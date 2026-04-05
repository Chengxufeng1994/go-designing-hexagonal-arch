package input_test

import (
	"errors"
	"testing"

	inputport "topologyinventory/internal/application/ports/input"
	outputport "topologyinventory/internal/application/ports/output"
	"topologyinventory/internal/domain/entity"
	"topologyinventory/internal/domain/valueobject"
)

type stubRouterManagementOutputPort struct {
	retrieveID      valueobject.ID
	retrievedRouter entity.Router
	retrieveErr     error
	persistedRouter entity.Router
	persistedResult entity.Router
	persistErr      error
	retrieveCalls   int
	persistCalls    int
}

var _ outputport.RouterManagementOutputPort = (*stubRouterManagementOutputPort)(nil)

func (s *stubRouterManagementOutputPort) RetrieveRouter(id valueobject.ID) (entity.Router, error) {
	s.retrieveID = id
	s.retrieveCalls++
	return s.retrievedRouter, s.retrieveErr
}

func (s *stubRouterManagementOutputPort) PersistRouter(router entity.Router) (entity.Router, error) {
	s.persistedRouter = router
	s.persistCalls++
	if s.persistedResult != (entity.Router{}) {
		return s.persistedResult, s.persistErr
	}
	return router, s.persistErr
}

func TestRouterManagementInputPortCreateRouter(t *testing.T) {
	corePort := inputport.NewRouterManagementInputPort(&stubRouterManagementOutputPort{})
	coreRouter := corePort.CreateRouter(
		inputTestVendor(),
		inputTestModel(),
		inputTestIP(),
		inputTestLocation(),
		valueobject.RouterTypeCore,
	)

	if !coreRouter.RouterType.Equal(valueobject.RouterTypeCore) {
		t.Fatalf("expected core router type, got %s", coreRouter.RouterType.Value())
	}

	if coreRouter.ID != (valueobject.ID{}) {
		t.Fatalf("expected zero id for newly created router")
	}

	edgeRouter := corePort.CreateRouter(
		inputTestVendor(),
		inputTestModel(),
		inputTestIP(),
		inputTestLocation(),
		valueobject.RouterTypeEdge,
	)

	if !edgeRouter.RouterType.Equal(valueobject.RouterTypeEdge) {
		t.Fatalf("expected edge router type, got %s", edgeRouter.RouterType.Value())
	}
}

func TestRouterManagementInputPortAddAndRemoveRouter(t *testing.T) {
	port := inputport.NewRouterManagementInputPort(&stubRouterManagementOutputPort{})
	coreRouter := entity.NewCoreRouter(
		mustInputID(t, "11111111-1111-1111-1111-111111111111"),
		inputTestVendor(),
		inputTestModel(),
		inputTestIP(),
		inputTestLocation(),
		nil,
	)
	childRouter := entity.NewEdgeRouter(
		mustInputID(t, "22222222-2222-2222-2222-222222222222"),
		inputTestVendor(),
		inputTestModel(),
		mustInputIP(t, "192.168.0.11"),
		inputTestLocation(),
		nil,
	).Router

	updatedCore, err := port.AddRouterToCoreRouter(childRouter, coreRouter)
	if err != nil {
		t.Fatalf("AddRouterToCoreRouter() error = %v", err)
	}

	if len(updatedCore.Routers) != 1 {
		t.Fatalf("expected 1 child router, got %d", len(updatedCore.Routers))
	}

	removedRouter, err := port.RemoveRouterFromCoreRouter(childRouter, updatedCore)
	if err != nil {
		t.Fatalf("RemoveRouterFromCoreRouter() error = %v", err)
	}

	if removedRouter.ID != childRouter.ID {
		t.Fatalf("expected removed router %s, got %s", childRouter.ID.String(), removedRouter.ID.String())
	}
}

func TestRouterManagementInputPortRetrieveAndPersistRouter(t *testing.T) {
	routerID := mustInputID(t, "11111111-1111-1111-1111-111111111111")
	router := entity.NewRouter(
		routerID,
		inputTestVendor(),
		inputTestModel(),
		inputTestIP(),
		inputTestLocation(),
		valueobject.RouterTypeEdge,
	)
	output := &stubRouterManagementOutputPort{
		retrievedRouter: router,
		persistedResult: router,
	}
	port := inputport.NewRouterManagementInputPort(output)

	retrieved, err := port.RetrieveRouter(routerID)
	if err != nil {
		t.Fatalf("RetrieveRouter() error = %v", err)
	}

	if retrieved.ID != routerID {
		t.Fatalf("expected router %s, got %s", routerID.String(), retrieved.ID.String())
	}

	persisted, err := port.PersistRouter(router)
	if err != nil {
		t.Fatalf("PersistRouter() error = %v", err)
	}

	if persisted.ID != routerID {
		t.Fatalf("expected persisted router %s, got %s", routerID.String(), persisted.ID.String())
	}

	if output.retrieveCalls != 1 || output.persistCalls != 1 {
		t.Fatalf("expected 1 retrieve and 1 persist call, got %d and %d", output.retrieveCalls, output.persistCalls)
	}
}

func TestRouterManagementInputPortPropagatesOutputErrors(t *testing.T) {
	routerID := mustInputID(t, "11111111-1111-1111-1111-111111111111")
	router := entity.NewRouter(
		routerID,
		inputTestVendor(),
		inputTestModel(),
		inputTestIP(),
		inputTestLocation(),
		valueobject.RouterTypeEdge,
	)
	retrieveErr := errors.New("retrieve failed")
	persistErr := errors.New("persist failed")
	port := inputport.NewRouterManagementInputPort(&stubRouterManagementOutputPort{
		retrieveErr: retrieveErr,
		persistErr:  persistErr,
	})

	if _, err := port.RetrieveRouter(routerID); !errors.Is(err, retrieveErr) {
		t.Fatalf("expected retrieve err %v, got %v", retrieveErr, err)
	}

	if _, err := port.PersistRouter(router); !errors.Is(err, persistErr) {
		t.Fatalf("expected persist err %v, got %v", persistErr, err)
	}
}

func mustInputID(t interface {
	Helper()
	Fatalf(string, ...any)
}, value string) valueobject.ID {
	t.Helper()
	id, err := valueobject.NewID(value)
	if err != nil {
		t.Fatalf("NewID() error = %v", err)
	}
	return id
}

func mustInputIP(t interface {
	Helper()
	Fatalf(string, ...any)
}, value string) valueobject.IP {
	t.Helper()
	ip, err := valueobject.NewIP(value)
	if err != nil {
		t.Fatalf("NewIP() error = %v", err)
	}
	return ip
}
