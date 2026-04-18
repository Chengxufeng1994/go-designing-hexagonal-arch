package output

import (
	"topologyinventory/internal/domain/inventorycore/entity"
	"topologyinventory/internal/domain/valueobject"
)

// RouterManagementOutputPort mirrors the Java Chapter 08 interface.
// RetrieveRouter returns entity.Router (interface) because the concrete type is
// RouterBase, EdgeRouter, or CoreRouter — Go's equivalent of Java's base-class polymorphism.
type RouterManagementOutputPort interface {
	RetrieveRouter(id valueobject.ID) (entity.Router, error)
	RemoveRouter(id valueobject.ID) (entity.Router, error)
	PersistRouter(router entity.Router) (entity.Router, error)
}
