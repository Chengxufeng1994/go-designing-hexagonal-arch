package deserializer

import (
	"encoding/json"
	"io"
	"net/http"

	"topologyinventory/internal/domain/valueobject"
)

type LocationDeserializer struct{}

func NewLocationDeserializer() LocationDeserializer {
	return LocationDeserializer{}
}

func (deserializer LocationDeserializer) Deserialize(r *http.Request) (valueobject.Location, error) {
	return GetLocation(r.Body)
}

func GetLocation(reader io.Reader) (valueobject.Location, error) {
	var location valueobject.Location
	err := json.NewDecoder(reader).Decode(&location)
	return location, err
}
