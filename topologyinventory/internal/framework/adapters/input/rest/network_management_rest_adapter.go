package rest

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"topologyinventory/internal/application/usecases"
	"topologyinventory/internal/domain/valueobject"
	restconverter "topologyinventory/internal/framework/adapters/input/rest/converter"
	networkrequest "topologyinventory/internal/framework/adapters/input/rest/request/network"
)

type NetworkManagementAdapter struct {
	switchManagementUseCase  usecases.SwitchManagementUseCase
	networkManagementUseCase usecases.NetworkManagementUseCase
}

func NewNetworkManagementAdapter(
	networkManagementUseCase usecases.NetworkManagementUseCase,
	switchManagementUseCase usecases.SwitchManagementUseCase,
) NetworkManagementAdapter {
	return NetworkManagementAdapter{
		switchManagementUseCase:  switchManagementUseCase,
		networkManagementUseCase: networkManagementUseCase,
	}
}

func (a NetworkManagementAdapter) MountRoutes(r chi.Router) {
	r.Post("/add/{switchId}", a.AddNetworkToSwitch)
	r.Delete("/{networkName}/from/{switchId}", a.RemoveNetworkFromSwitch)
}

// AddNetworkToSwitch godoc
// @Summary Add network to switch
// @Description Add network to a switch
// @Tags network
// @Accept json
// @Produce json
// @Param switchId path string true "Switch ID"
// @Param addNetwork body network.AddNetwork true "Add Network"
// @Success 200 {object} entity.Switch
// @Failure 400 {string} string
// @Router /network/add/{switchId} [post]
func (a NetworkManagementAdapter) AddNetworkToSwitch(w http.ResponseWriter, r *http.Request) {
	var addNetwork networkrequest.AddNetwork
	err := json.NewDecoder(r.Body).Decode(&addNetwork)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	switchID, err := restconverter.IDFromPath(r, "switchId")
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	networkSwitch, err := a.switchManagementUseCase.RetrieveSwitch(switchID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	address, err := valueobject.NewIP(addNetwork.NetworkAddress)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	network, err := valueobject.NewNetwork(address, addNetwork.NetworkName, addNetwork.NetworkCidr)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	updatedSwitch, err := a.networkManagementUseCase.AddNetworkToSwitch(network, networkSwitch)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if err := json.NewEncoder(w).Encode(updatedSwitch); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

// RemoveNetworkFromSwitch godoc
// @Summary Remove network from switch
// @Description Remove network from a switch
// @Tags network
// @Produce json
// @Param networkName path string true "Network Name"
// @Param switchId path string true "Switch ID"
// @Success 200 {object} entity.Switch
// @Failure 400 {string} string
// @Router /network/{networkName}/from/{switchId} [delete]
func (a NetworkManagementAdapter) RemoveNetworkFromSwitch(w http.ResponseWriter, r *http.Request) {
	switchID, err := restconverter.IDFromPath(r, "switchId")
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	networkName := chi.URLParam(r, "networkName")

	networkSwitch, err := a.switchManagementUseCase.RetrieveSwitch(switchID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	updatedSwitch, err := a.networkManagementUseCase.RemoveNetworkFromSwitch(networkName, networkSwitch)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if err := json.NewEncoder(w).Encode(updatedSwitch); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}
