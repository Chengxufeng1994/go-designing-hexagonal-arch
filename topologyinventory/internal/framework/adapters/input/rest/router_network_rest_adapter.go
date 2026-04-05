package rest

import (
	"encoding/json"
	"net/http"
	"strconv"

	outputport "topologyinventory/internal/application/ports/output"
	"topologyinventory/internal/application/usecases"
	inputadapter "topologyinventory/internal/framework/adapters/input"
	"topologyinventory/internal/framework/adapters/output/file/mappers"
)

type RouterNetworkRESTAdapter struct {
	inputadapter.BaseRouterNetworkAdapter
}

func NewRouterNetworkRESTAdapter(
	routerStore inputadapter.EdgeRouterStore,
	networkManagementUseCase usecases.NetworkManagementUseCase,
	notifyOutputPort outputport.NotifyEventOutputPort,
) RouterNetworkRESTAdapter {
	return RouterNetworkRESTAdapter{
		BaseRouterNetworkAdapter: inputadapter.NewBaseRouterNetworkAdapterWithNotify(
			routerStore,
			networkManagementUseCase,
			notifyOutputPort,
		),
	}
}

func (a RouterNetworkRESTAdapter) HandleAddNetwork(w http.ResponseWriter, r *http.Request) {
	setResponseHeaders(w)

	cidr, err := strconv.Atoi(r.URL.Query().Get("cidr"))
	if err != nil {
		http.Error(w, "invalid cidr", http.StatusBadRequest)
		return
	}

	router, err := a.BaseRouterNetworkAdapter.AddNetworkToRouter(
		r.URL.Query().Get("routerId"),
		r.URL.Query().Get("address"),
		r.URL.Query().Get("name"),
		cidr,
	)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if err := json.NewEncoder(w).Encode(mappers.RouterJSONFileMapper{}.ToJSON(router)); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (a RouterNetworkRESTAdapter) HandleGetRouter(w http.ResponseWriter, r *http.Request) {
	setResponseHeaders(w)

	router, err := a.BaseRouterNetworkAdapter.GetRouter(r.URL.Query().Get("routerId"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if err := json.NewEncoder(w).Encode(mappers.RouterJSONFileMapper{}.ToJSON(router)); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func setResponseHeaders(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")
}
