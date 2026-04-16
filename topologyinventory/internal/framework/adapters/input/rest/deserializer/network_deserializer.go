package deserializer

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"

	"topologyinventory/internal/domain/valueobject"
)

type NetworkDeserializer struct{}

func NewNetworkDeserializer() NetworkDeserializer {
	return NetworkDeserializer{}
}

func (deserializer NetworkDeserializer) Deserialize(r *http.Request) (valueobject.Network, error) {
	return GetNetworkDeserialized(r.Body)
}

type networkJSON struct {
	NetworkAddress ipJSON `json:"networkAddress"`
	NetworkName    string `json:"networkName"`
	NetworkCidr    int    `json:"networkCidr"`
}

func GetNetworkDeserialized(reader interface{}) (valueobject.Network, error) {
	var sourceReader strings.Reader
	switch value := reader.(type) {
	case string:
		sourceReader = *strings.NewReader(value)
		return decodeNetwork(&sourceReader)
	case io.Reader:
		return decodeNetwork(value)
	default:
		return valueobject.Network{}, valueobject.ErrInvalidCIDR
	}
}

func decodeNetwork(reader io.Reader) (valueobject.Network, error) {
	var rawNetwork networkJSON
	err := json.NewDecoder(reader).Decode(&rawNetwork)
	if err != nil {
		return valueobject.Network{}, err
	}

	address, err := valueobject.NewIP(rawNetwork.NetworkAddress.IPAddress)
	if err != nil {
		return valueobject.Network{}, err
	}

	return valueobject.NewNetwork(address, rawNetwork.NetworkName, rawNetwork.NetworkCidr)
}
