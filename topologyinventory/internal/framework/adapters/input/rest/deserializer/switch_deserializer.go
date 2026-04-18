package deserializer

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"

	"topologyinventory/internal/domain/inventorycore/entity"
	"topologyinventory/internal/domain/valueobject"
)

type SwitchDeserializer struct{}

func NewSwitchDeserializer() SwitchDeserializer {
	return SwitchDeserializer{}
}

func (deserializer SwitchDeserializer) Deserialize(r *http.Request) (entity.Switch, error) {
	return GetSwitchDeserialized(r.Body)
}

type switchJSON struct {
	ID             idJSON                 `json:"id"`
	RouterID       idJSON                 `json:"routerId"`
	Vendor         valueobject.Vendor     `json:"vendor"`
	Model          valueobject.Model      `json:"model"`
	IP             ipJSON                 `json:"ip"`
	Location       json.RawMessage        `json:"location"`
	SwitchType     valueobject.SwitchType `json:"switchType"`
	SwitchNetworks []json.RawMessage      `json:"switchNetworks"`
}

func GetSwitchDeserialized(reader interface{}) (entity.Switch, error) {
	var sourceReader strings.Reader
	switch value := reader.(type) {
	case string:
		sourceReader = *strings.NewReader(value)
		return decodeSwitch(&sourceReader)
	case io.Reader:
		return decodeSwitch(value)
	default:
		return entity.Switch{}, valueobject.ErrInvalidID
	}
}

func decodeSwitch(reader io.Reader) (entity.Switch, error) {
	var rawSwitch switchJSON
	err := json.NewDecoder(reader).Decode(&rawSwitch)
	if err != nil {
		return entity.Switch{}, err
	}

	switchID, err := valueobject.NewID(rawSwitch.ID.UUID)
	if err != nil {
		return entity.Switch{}, err
	}

	routerID, err := valueobject.NewID(rawSwitch.RouterID.UUID)
	if err != nil {
		return entity.Switch{}, err
	}

	ip, err := valueobject.NewIP(rawSwitch.IP.IPAddress)
	if err != nil {
		return entity.Switch{}, err
	}

	location, err := GetLocation(strings.NewReader(string(rawSwitch.Location)))
	if err != nil {
		return entity.Switch{}, err
	}

	switchNetworks := make([]valueobject.Network, 0, len(rawSwitch.SwitchNetworks))
	for _, rawNetwork := range rawSwitch.SwitchNetworks {
		network, networkErr := GetNetworkDeserialized(string(rawNetwork))
		if networkErr != nil {
			return entity.Switch{}, networkErr
		}
		switchNetworks = append(switchNetworks, network)
	}

	return entity.NewSwitch(
		switchID,
		routerID,
		rawSwitch.Vendor,
		rawSwitch.Model,
		ip,
		location,
		rawSwitch.SwitchType,
		switchNetworks,
	), nil
}
