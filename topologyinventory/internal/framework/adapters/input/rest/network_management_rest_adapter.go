package rest

import (
	"encoding/json"
	"net/http"
	"strconv"

	"topologyinventory/internal/application/usecases"
	"topologyinventory/internal/domain/valueobject"
)

type NetworkManagementGenericAdapter struct {
	networkUseCase usecases.NetworkManagementUseCase
	switchUseCase  usecases.SwitchManagementUseCase
}

func NewNetworkManagementGenericAdapter(
	useCase usecases.NetworkManagementUseCase,
	switchUseCase usecases.SwitchManagementUseCase,
) NetworkManagementGenericAdapter {
	return NetworkManagementGenericAdapter{networkUseCase: useCase, switchUseCase: switchUseCase}
}

func (a NetworkManagementGenericAdapter) AddNetworkToSwitch(
	w http.ResponseWriter,
	r *http.Request,
) {
	w.Header().Set("Content-Type", "application/json")

	switchID, err := valueobject.NewID(r.URL.Query().Get("switchId"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	address, err := valueobject.NewIP(r.URL.Query().Get("address"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	cidr, err := strconv.Atoi(r.URL.Query().Get("cidr"))
	if err != nil {
		http.Error(w, "invalid cidr", http.StatusBadRequest)
		return
	}
	networkName := r.URL.Query().Get("name")

	network, err := a.networkUseCase.CreateNetwork(address, networkName, cidr)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	networkSwitch, err := a.switchUseCase.RetrieveSwitch(switchID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	updatedSwitch, err := a.networkUseCase.AddNetworkToSwitch(network, networkSwitch)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if err := json.NewEncoder(w).Encode(toSwitchResponse(updatedSwitch)); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (a NetworkManagementGenericAdapter) RemoveNetworkFromSwitch(
	w http.ResponseWriter,
	r *http.Request,
) {
	w.Header().Set("Content-Type", "application/json")

	switchID, err := valueobject.NewID(r.URL.Query().Get("switchId"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	networkName := r.URL.Query().Get("name")

	networkSwitch, err := a.switchUseCase.RetrieveSwitch(switchID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	updatedSwitch, err := a.networkUseCase.RemoveNetworkFromSwitch(networkName, networkSwitch)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if err := json.NewEncoder(w).Encode(toSwitchResponse(updatedSwitch)); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}
