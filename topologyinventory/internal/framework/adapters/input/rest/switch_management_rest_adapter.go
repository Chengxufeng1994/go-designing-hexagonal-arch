package rest

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"topologyinventory/internal/application/usecases"
	"topologyinventory/internal/domain/inventorycore/entity"
	"topologyinventory/internal/domain/valueobject"
	restconverter "topologyinventory/internal/framework/adapters/input/rest/converter"
	switchrequest "topologyinventory/internal/framework/adapters/input/rest/request/aswitch"
)

type SwitchManagementAdapter struct {
	switchManagementUseCase usecases.SwitchManagementUseCase
	routerManagementUseCase usecases.RouterManagementUseCase
}

func NewSwitchManagementAdapter(
	switchManagementUseCase usecases.SwitchManagementUseCase,
	routerManagementUseCase usecases.RouterManagementUseCase,
) SwitchManagementAdapter {
	return SwitchManagementAdapter{
		switchManagementUseCase: switchManagementUseCase,
		routerManagementUseCase: routerManagementUseCase,
	}
}

func (a SwitchManagementAdapter) MountRoutes(r chi.Router) {
	r.Get("/{id}", a.RetrieveSwitch)
	r.Post("/create/{edgeRouterId}", a.CreateAndAddSwitchToEdgeRouter)
	r.Delete("/{switchId}/from/{edgeRouterId}", a.RemoveSwitchFromEdgeRouter)
}

// RetrieveSwitch godoc
// @Summary Retrieve a switch
// @Description Retrieve a switch from an edge router
// @Tags switch
// @Produce json
// @Param id path string true "Switch ID"
// @Success 200 {object} entity.Switch
// @Failure 400 {string} string
// @Router /switch/{id} [get]
func (a SwitchManagementAdapter) RetrieveSwitch(w http.ResponseWriter, r *http.Request) {
	switchID, err := restconverter.IDFromPath(r, "id")
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	networkSwitch, err := a.switchManagementUseCase.RetrieveSwitch(switchID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if err := json.NewEncoder(w).Encode(networkSwitch); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

// CreateAndAddSwitchToEdgeRouter godoc
// @Summary Create and add switch
// @Description Create switch and add to an edge router
// @Tags switch
// @Accept json
// @Produce json
// @Param edgeRouterId path string true "Edge Router ID"
// @Param createSwitch body aswitch.CreateSwitch true "Create Switch"
// @Success 200 {object} entity.EdgeRouter
// @Failure 400 {string} string
// @Router /switch/create/{edgeRouterId} [post]
func (a SwitchManagementAdapter) CreateAndAddSwitchToEdgeRouter(
	w http.ResponseWriter,
	r *http.Request,
) {
	var createSwitch switchrequest.CreateSwitch
	err := json.NewDecoder(r.Body).Decode(&createSwitch)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	edgeRouterID, err := restconverter.IDFromPath(r, "edgeRouterId")
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	ip, err := valueobject.NewIP(createSwitch.IP)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	newSwitch, err := a.switchManagementUseCase.CreateSwitch(
		createSwitch.Vendor,
		createSwitch.Model,
		ip,
		createSwitch.Location,
		createSwitch.SwitchType,
	)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	router, err := a.routerManagementUseCase.RetrieveRouter(edgeRouterID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if !router.GetRouterType().Equal(valueobject.RouterTypeEdge) {
		http.Error(w, "please inform the id of an edge router to add a switch", http.StatusBadRequest)
		return
	}

	edgeRouter, ok := router.(entity.EdgeRouter)
	if !ok {
		http.Error(w, "router is not an edge router", http.StatusBadRequest)
		return
	}

	updatedRouter, err := a.switchManagementUseCase.AddSwitchToEdgeRouter(newSwitch, edgeRouter)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	persistedRouter, err := a.routerManagementUseCase.PersistRouter(updatedRouter)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	persistedEdgeRouter, ok := persistedRouter.(entity.EdgeRouter)
	if !ok {
		http.Error(w, "router is not an edge router", http.StatusInternalServerError)
		return
	}

	if err := json.NewEncoder(w).Encode(persistedEdgeRouter); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

// RemoveSwitchFromEdgeRouter godoc
// @Summary Remove switch from edge router
// @Description Remove switch from an edge router
// @Tags switch
// @Produce json
// @Param switchId path string true "Switch ID"
// @Param edgeRouterId path string true "Edge Router ID"
// @Success 200 {object} entity.EdgeRouter
// @Failure 400 {string} string
// @Router /switch/{switchId}/from/{edgeRouterId} [delete]
func (a SwitchManagementAdapter) RemoveSwitchFromEdgeRouter(
	w http.ResponseWriter,
	r *http.Request,
) {
	switchID, err := restconverter.IDFromPath(r, "switchId")
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	edgeRouterID, err := restconverter.IDFromPath(r, "edgeRouterId")
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	rawEdgeRouter, err := a.routerManagementUseCase.RetrieveRouter(edgeRouterID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	edgeRouter, ok := rawEdgeRouter.(entity.EdgeRouter)
	if !ok {
		http.Error(w, "router is not an edge router", http.StatusBadRequest)
		return
	}

	networkSwitch, ok := edgeRouter.GetSwitches()[switchID]
	if !ok {
		http.Error(w, "switch not found in edge router", http.StatusBadRequest)
		return
	}

	updatedRouter, err := a.switchManagementUseCase.RemoveSwitchFromEdgeRouter(networkSwitch, edgeRouter)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	persistedRouter, err := a.routerManagementUseCase.PersistRouter(updatedRouter)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	persistedEdgeRouter, ok := persistedRouter.(entity.EdgeRouter)
	if !ok {
		http.Error(w, "router is not an edge router", http.StatusInternalServerError)
		return
	}

	if err := json.NewEncoder(w).Encode(persistedEdgeRouter); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}
