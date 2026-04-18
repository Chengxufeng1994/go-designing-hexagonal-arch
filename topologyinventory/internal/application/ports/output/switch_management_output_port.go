package output

import (
	"topologyinventory/internal/domain/inventorycore/entity"
	"topologyinventory/internal/domain/valueobject"
)

type SwitchManagementOutputPort interface {
	RetrieveSwitch(id valueobject.ID) (entity.Switch, error)
}
