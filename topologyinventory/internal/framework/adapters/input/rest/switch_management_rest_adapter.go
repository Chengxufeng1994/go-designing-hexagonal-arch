package rest

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
	"topologyinventory/internal/application/usecases"
	"topologyinventory/internal/domain/entity"
	"topologyinventory/internal/domain/valueobject"
)

type SwitchManagementGenericAdapter struct {
	switchUseCase usecases.SwitchManagementUseCase
	routerUseCase usecases.RouterManagementUseCase
}

func NewSwitchManagementGenericAdapter(
	switchUseCase usecases.SwitchManagementUseCase,
	routerUseCase usecases.RouterManagementUseCase,
) SwitchManagementGenericAdapter {
	return SwitchManagementGenericAdapter{
		switchUseCase: switchUseCase,
		routerUseCase: routerUseCase,
	}
}

func (a SwitchManagementGenericAdapter) RetrieveSwitch(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	switchIDValue := mux.Vars(r)["id"]
	if switchIDValue == "" {
		switchIDValue = r.URL.Query().Get("switchId")
	}

	switchID, err := valueobject.NewID(switchIDValue)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	networkSwitch, err := a.switchUseCase.RetrieveSwitch(switchID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if err := json.NewEncoder(w).Encode(toSwitchResponse(networkSwitch)); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (a SwitchManagementGenericAdapter) CreateAndAddSwitchToEdgeRouter(
	w http.ResponseWriter,
	r *http.Request,
) {
	w.Header().Set("Content-Type", "application/json")

	edgeRouterID, err := valueobject.NewID(r.URL.Query().Get("routerId"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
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
	switchType, err := valueobject.NewSwitchType(r.URL.Query().Get("type"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	networkSwitch, err := a.switchUseCase.CreateSwitch(vendor, model, ip, location, switchType)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	router, err := a.routerUseCase.RetrieveRouter(edgeRouterID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if !router.GetRouterType().Equal(valueobject.RouterTypeEdge) {
		http.Error(w, "router is not an edge router", http.StatusBadRequest)
		return
	}
	edgeRouter, ok := router.(entity.EdgeRouter)
	if !ok {
		http.Error(w, "router is not an edge router", http.StatusBadRequest)
		return
	}

	updatedRouter, err := a.switchUseCase.AddSwitchToEdgeRouter(networkSwitch, edgeRouter)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	persistedRouter, err := a.routerUseCase.PersistRouter(updatedRouter)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	persistedEdgeRouter, ok := persistedRouter.(entity.EdgeRouter)
	if !ok {
		http.Error(w, "router is not an edge router", http.StatusInternalServerError)
		return
	}

	if err := json.NewEncoder(w).Encode(toEdgeRouterResponse(persistedEdgeRouter)); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (a SwitchManagementGenericAdapter) RemoveSwitchFromEdgeRouter(
	w http.ResponseWriter,
	r *http.Request,
) {
	w.Header().Set("Content-Type", "application/json")

	edgeRouterID, err := valueobject.NewID(r.URL.Query().Get("edgeRouterId"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	switchID, err := valueobject.NewID(r.URL.Query().Get("switchId"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	router, err := a.routerUseCase.RetrieveRouter(edgeRouterID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if !router.GetRouterType().Equal(valueobject.RouterTypeEdge) {
		http.Error(w, "router is not an edge router", http.StatusBadRequest)
		return
	}
	edgeRouter, ok := router.(entity.EdgeRouter)
	if !ok {
		http.Error(w, "router is not an edge router", http.StatusBadRequest)
		return
	}

	networkSwitch, ok := edgeRouter.Switches[switchID]
	if !ok {
		http.Error(w, "switch not found in edge router", http.StatusBadRequest)
		return
	}

	updatedRouter, err := a.switchUseCase.RemoveSwitchFromEdgeRouter(networkSwitch, edgeRouter)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	persistedRouter, err := a.routerUseCase.PersistRouter(updatedRouter)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	persistedEdgeRouter, ok := persistedRouter.(entity.EdgeRouter)
	if !ok {
		http.Error(w, "router is not an edge router", http.StatusInternalServerError)
		return
	}

	if err := json.NewEncoder(w).Encode(toEdgeRouterResponse(persistedEdgeRouter)); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}
