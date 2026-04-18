package entity

import (
	"errors"
	"maps"

	"topologyinventory/internal/domain/inventorycore/specification"
	"topologyinventory/internal/domain/valueobject"
)

var (
	ErrSwitchCountryMismatch  = errors.New("switch country mismatch")
	ErrSwitchIPConflict       = errors.New("switch ip conflicts with edge router")
	ErrSwitchNetworksNotEmpty = errors.New("switch networks not empty")
	ErrRouterLocationCity     = errors.New("router location city is not allowed")
)

type EdgeRouter struct {
	RouterBase
	Switches map[valueobject.ID]Switch
}

func NewEdgeRouter(
	id valueobject.ID,
	vendor valueobject.Vendor,
	model valueobject.Model,
	ip valueobject.IP,
	location valueobject.Location,
	switches map[valueobject.ID]Switch,
) EdgeRouter {
	if switches == nil {
		switches = map[valueobject.ID]Switch{}
	}

	return EdgeRouter{
		RouterBase: NewRouter(id, vendor, model, ip, location, valueobject.RouterTypeEdge),
		Switches:   switches,
	}
}

func (r EdgeRouter) GetSwitchCount() int {
	return len(r.Switches)
}

func (r EdgeRouter) GetSwitches() map[valueobject.ID]Switch {
	cloned := make(map[valueobject.ID]Switch, len(r.Switches))
	maps.Copy(cloned, r.Switches)
	return cloned
}

func (r *EdgeRouter) AddSwitch(anySwitch Switch) error {
	sameCountrySpec := specification.NewSameCountrySpecification(*r)
	if err := sameCountrySpec.Check(anySwitch); err != nil {
		return ErrSwitchCountryMismatch
	}

	sameIPSpec := specification.NewSameIPSpecification(*r)
	if err := sameIPSpec.Check(anySwitch); err != nil {
		return ErrSwitchIPConflict
	}

	r.Switches[anySwitch.ID] = anySwitch
	return nil
}

func (r *EdgeRouter) RemoveSwitch(anySwitch Switch) (Switch, error) {
	emptySwitchSpec := specification.NewEmptyNetworkSpecification()
	if err := emptySwitchSpec.Check(anySwitch); err != nil {
		return Switch{}, ErrSwitchNetworksNotEmpty
	}

	removed := r.Switches[anySwitch.ID]
	delete(r.Switches, anySwitch.ID)
	return removed, nil
}

func (r EdgeRouter) ChangeLocation(location valueobject.Location) (Router, error) {
	allowedCountrySpec := specification.NewAllowedCountrySpecification()
	if err := allowedCountrySpec.Check(location); err != nil {
		return nil, ErrRouterLocationCountry
	}

	allowedCitySpec := specification.NewAllowedCitySpecification()
	if err := allowedCitySpec.Check(location); err != nil {
		return nil, ErrRouterLocationCity
	}

	r.Location = location
	return r, nil
}
