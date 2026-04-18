package deserializer

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"

	"topologyinventory/internal/domain/inventorycore/entity"
	"topologyinventory/internal/domain/valueobject"
)

type RouterDeserializer struct{}

func NewRouterDeserializer() RouterDeserializer {
	return RouterDeserializer{}
}

func (deserializer RouterDeserializer) Deserialize(r *http.Request) (entity.Router, error) {
	return GetRouterDeserialized(r.Body)
}

type idJSON struct {
	UUID string `json:"uuid"`
}

type ipJSON struct {
	IPAddress string `json:"ipAddress"`
}

type routerJSON struct {
	ID         idJSON                     `json:"id"`
	Vendor     valueobject.Vendor         `json:"vendor"`
	Model      valueobject.Model          `json:"model"`
	IP         ipJSON                     `json:"ip"`
	Location   json.RawMessage            `json:"location"`
	RouterType valueobject.RouterType     `json:"routerType"`
	Routers    map[string]json.RawMessage `json:"routers"`
	Switches   map[string]json.RawMessage `json:"switches"`
}

func GetRouterDeserialized(reader interface{}) (entity.Router, error) {
	var sourceReader strings.Reader
	switch value := reader.(type) {
	case string:
		sourceReader = *strings.NewReader(value)
		return decodeRouter(&sourceReader)
	case io.Reader:
		return decodeRouter(value)
	default:
		return nil, valueobject.ErrInvalidID
	}
}

func decodeRouter(reader io.Reader) (entity.Router, error) {
	var rawRouter routerJSON
	err := json.NewDecoder(reader).Decode(&rawRouter)
	if err != nil {
		return nil, err
	}

	routerID, err := valueobject.NewID(rawRouter.ID.UUID)
	if err != nil {
		return nil, err
	}

	ip, err := valueobject.NewIP(rawRouter.IP.IPAddress)
	if err != nil {
		return nil, err
	}

	location, err := GetLocation(strings.NewReader(string(rawRouter.Location)))
	if err != nil {
		return nil, err
	}

	switch rawRouter.RouterType {
	case valueobject.RouterTypeCore:
		router := entity.NewCoreRouter(routerID, rawRouter.Vendor, rawRouter.Model, ip, location, nil)
		for _, childRouterJSON := range rawRouter.Routers {
			childRouter, childErr := GetRouterDeserialized(string(childRouterJSON))
			if childErr != nil {
				return nil, childErr
			}
			router.Routers[childRouter.GetID()] = childRouter
		}
		return router, nil
	case valueobject.RouterTypeEdge:
		router := entity.NewEdgeRouter(routerID, rawRouter.Vendor, rawRouter.Model, ip, location, nil)
		for _, childSwitchJSON := range rawRouter.Switches {
			childSwitch, childErr := GetSwitchDeserialized(string(childSwitchJSON))
			if childErr != nil {
				return nil, childErr
			}
			router.Switches[childSwitch.ID] = childSwitch
		}
		return router, nil
	default:
		return entity.NewRouter(routerID, rawRouter.Vendor, rawRouter.Model, ip, location, rawRouter.RouterType), nil
	}
}
