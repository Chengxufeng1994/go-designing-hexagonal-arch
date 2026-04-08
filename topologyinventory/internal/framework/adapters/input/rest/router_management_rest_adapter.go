package rest

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
	"topologyinventory/internal/application/usecases"
	"topologyinventory/internal/domain/entity"
	"topologyinventory/internal/domain/valueobject"
)

type RouterManagementGenericAdapter struct {
	routerUseCase usecases.RouterManagementUseCase
}

func NewRouterManagementGenericAdapter(
	routerUseCase usecases.RouterManagementUseCase,
) RouterManagementGenericAdapter {
	return RouterManagementGenericAdapter{routerUseCase: routerUseCase}
}

func (a RouterManagementGenericAdapter) RetrieveRouter(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	routerIDValue := mux.Vars(r)["id"]
	if routerIDValue == "" {
		routerIDValue = r.URL.Query().Get("routerId")
	}

	routerID, err := valueobject.NewID(routerIDValue)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	raw, err := a.routerUseCase.RetrieveRouter(routerID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	switch router := raw.(type) {
	case entity.CoreRouter:
		if err := json.NewEncoder(w).Encode(toCoreRouterResponse(router)); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	case entity.EdgeRouter:
		if err := json.NewEncoder(w).Encode(toEdgeRouterResponse(router)); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	case entity.RouterBase:
		if err := json.NewEncoder(w).Encode(toRouterResponse(router)); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	default:
		http.Error(w, "unknown router type", http.StatusInternalServerError)
	}
}

func (a RouterManagementGenericAdapter) RemoveRouter(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	routerIDValue := mux.Vars(r)["id"]
	if routerIDValue == "" {
		routerIDValue = r.URL.Query().Get("routerId")
	}

	routerID, err := valueobject.NewID(routerIDValue)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	removedRouter, err := a.routerUseCase.RemoveRouter(routerID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if err := json.NewEncoder(w).Encode(toRouterResponse(removedRouter)); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (a RouterManagementGenericAdapter) CreateRouter(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	vendor, err := valueobject.NewVendor(r.URL.Query().Get("vendor"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	model, err := valueobject.NewModel(r.URL.Query().Get("model"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	ip, err := valueobject.NewIP(r.URL.Query().Get("address"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	zipCode, err := strconv.Atoi(r.URL.Query().Get("zipCode"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	latitude, err := strconv.ParseFloat(r.URL.Query().Get("latitude"), 32)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	longitude, err := strconv.ParseFloat(r.URL.Query().Get("longitude"), 32)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	location := valueobject.NewLocation(
		r.URL.Query().Get("street"),
		r.URL.Query().Get("city"),
		r.URL.Query().Get("state"),
		zipCode,
		r.URL.Query().Get("country"),
		float32(latitude),
		float32(longitude),
	)
	routerType, err := valueobject.NewRouterType(r.URL.Query().Get("type"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	id, err := valueobject.NewID(uuid.New().String())
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	router, err := a.routerUseCase.CreateRouter(
		id,
		vendor,
		model,
		ip,
		location,
		routerType,
	)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	persistedRouter, err := a.routerUseCase.PersistRouter(router)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if err := json.NewEncoder(w).Encode(toRouterResponse(persistedRouter)); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (a RouterManagementGenericAdapter) AddRouterToCoreRouter(
	w http.ResponseWriter,
	r *http.Request,
) {
	w.Header().Set("Content-Type", "application/json")

	coreRouterID, err := valueobject.NewID(r.URL.Query().Get("coreRouterId"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	routerID, err := valueobject.NewID(r.URL.Query().Get("routerId"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	rawRouter, err := a.routerUseCase.RetrieveRouter(routerID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	rawCore, err := a.routerUseCase.RetrieveRouter(coreRouterID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	coreRouter, ok := rawCore.(entity.CoreRouter)
	if !ok {
		http.Error(w, "router is not a core router", http.StatusBadRequest)
		return
	}

	// rawRouter is entity.Router interface — pass directly to AddRouterToCoreRouter.
	// EdgeRouter and CoreRouter also satisfy entity.Router, so no extraction needed.
	updatedCore, err := a.routerUseCase.AddRouterToCoreRouter(rawRouter, coreRouter)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if err := json.NewEncoder(w).Encode(toCoreRouterResponse(updatedCore)); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (a RouterManagementGenericAdapter) RemoveRouterFromCoreRouter(
	w http.ResponseWriter,
	r *http.Request,
) {
	w.Header().Set("Content-Type", "application/json")

	coreRouterID, err := valueobject.NewID(r.URL.Query().Get("coreRouterId"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	routerID, err := valueobject.NewID(r.URL.Query().Get("routerId"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	rawRouter, err := a.routerUseCase.RetrieveRouter(routerID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	rawCore, err := a.routerUseCase.RetrieveRouter(coreRouterID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	coreRouter, ok := rawCore.(entity.CoreRouter)
	if !ok {
		http.Error(w, "router is not a core router", http.StatusBadRequest)
		return
	}

	removedRouter, err := a.routerUseCase.RemoveRouterFromCoreRouter(rawRouter, coreRouter)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	encodeRouterResponse(w, removedRouter)
}

type locationResponse struct {
	Address   string  `json:"address"`
	City      string  `json:"city"`
	State     string  `json:"state"`
	ZipCode   int     `json:"zipCode"`
	Country   string  `json:"country"`
	Latitude  float32 `json:"latitude"`
	Longitude float32 `json:"longitude"`
}

type routerResponse struct {
	RouterID     string           `json:"routerId"`
	RouterType   string           `json:"routerType"`
	Vendor       string           `json:"vendor"`
	Model        string           `json:"model"`
	IP           string           `json:"ip"`
	Protocol     string           `json:"protocol"`
	Location     locationResponse `json:"location"`
	ChildRouters []routerResponse `json:"childRouters,omitempty"`
	Switches     []switchResponse `json:"switches,omitempty"`
}

type switchResponse struct {
	SwitchID   string            `json:"switchId"`
	SwitchType string            `json:"switchType"`
	Vendor     string            `json:"vendor"`
	Model      string            `json:"model"`
	IP         string            `json:"ip"`
	Protocol   string            `json:"protocol"`
	Location   locationResponse  `json:"location"`
	Networks   []networkResponse `json:"networks,omitempty"`
}

type networkResponse struct {
	Address  string `json:"address"`
	Protocol string `json:"protocol"`
	Name     string `json:"name"`
	CIDR     int    `json:"cidr"`
}

func toRouterResponse(router entity.Router) routerResponse {
	return routerResponse{
		RouterID:   router.GetID().String(),
		RouterType: router.GetRouterType().Value(),
		Vendor:     router.GetVendor().Value(),
		Model:      router.GetModel().Value(),
		IP:         router.GetIP().Value(),
		Protocol:   router.GetIP().Protocol.Value(),
		Location:   toLocationResponse(router.GetLocation()),
	}
}

func encodeRouterResponse(w http.ResponseWriter, router entity.Router) {
	switch typedRouter := router.(type) {
	case entity.CoreRouter:
		if err := json.NewEncoder(w).Encode(toCoreRouterResponse(typedRouter)); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	case entity.EdgeRouter:
		if err := json.NewEncoder(w).Encode(toEdgeRouterResponse(typedRouter)); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	case entity.RouterBase:
		if err := json.NewEncoder(w).Encode(toRouterResponse(typedRouter)); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	default:
		http.Error(w, "unknown router type", http.StatusInternalServerError)
	}
}

func toCoreRouterResponse(router entity.CoreRouter) routerResponse {
	response := toRouterResponse(router)
	response.ChildRouters = make([]routerResponse, 0, len(router.Routers))
	for _, child := range router.GetRouters() {
		response.ChildRouters = append(response.ChildRouters, toRouterResponse(child))
	}
	return response
}

func toEdgeRouterResponse(router entity.EdgeRouter) routerResponse {
	response := toRouterResponse(router)
	response.Switches = make([]switchResponse, 0, len(router.Switches))
	for _, networkSwitch := range router.GetSwitches() {
		response.Switches = append(response.Switches, toSwitchResponse(networkSwitch))
	}
	return response
}

func toSwitchResponse(networkSwitch entity.Switch) switchResponse {
	response := switchResponse{
		SwitchID:   networkSwitch.ID.String(),
		SwitchType: networkSwitch.SwitchType.Value(),
		Vendor:     networkSwitch.Vendor.Value(),
		Model:      networkSwitch.Model.Value(),
		IP:         networkSwitch.IP.Value(),
		Protocol:   networkSwitch.IP.Protocol.Value(),
		Location:   toLocationResponse(networkSwitch.Location),
		Networks:   make([]networkResponse, 0, len(networkSwitch.SwitchNetworks)),
	}
	for _, network := range networkSwitch.SwitchNetworks {
		response.Networks = append(response.Networks, networkResponse{
			Address:  network.NetworkAddress.Value(),
			Protocol: network.NetworkAddress.Protocol.Value(),
			Name:     network.NetworkName,
			CIDR:     network.NetworkCidr,
		})
	}
	return response
}

func toLocationResponse(location valueobject.Location) locationResponse {
	return locationResponse{
		Address:   location.Address,
		City:      location.City,
		State:     location.State,
		ZipCode:   location.ZipCode,
		Country:   location.Country,
		Latitude:  location.Latitude,
		Longitude: location.Longitude,
	}
}
