package output

import (
	"topologyinventory/internal/domain/entity"
	"topologyinventory/internal/domain/valueobject"
)

type RouterManagementOutputPort interface {
	RetrieveRouter(id valueobject.ID) (entity.Router, error)
	PersistRouter(router entity.Router) (entity.Router, error)
}
