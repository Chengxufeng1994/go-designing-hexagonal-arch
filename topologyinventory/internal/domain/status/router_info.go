package status

import (
	"fmt"
	"strings"

	"topologyinventory/internal/domain/inventorycore/entity"
	"topologyinventory/internal/domain/valueobject"
)

type RouterInfo struct{}

func (RouterInfo) GetRouterStatus() string {
	vendor, _ := valueobject.NewVendor("CISCO")
	model, _ := valueobject.NewModel("XYZ0004")
	ip, _ := valueobject.NewIP("55.0.0.1")

	router := entity.NewCoreRouter(
		valueobject.ID{},
		vendor,
		model,
		ip,
		valueobject.Location{},
		nil,
	)

	return fmt.Sprintf(
		"Router with IP(ipAddress=%s, protocol=%s) is alive!",
		router.GetIP().Value(),
		strings.ToUpper(router.GetIP().Protocol.Value()),
	)
}
