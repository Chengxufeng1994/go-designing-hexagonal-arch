package rest

import (
	"encoding/json"
	"net/http"
	"strconv"

	"davivieira/internal/application/usecases"
	inputadapter "davivieira/internal/framework/adapters/input"
	"davivieira/internal/framework/adapters/output/file/mappers"
)

type RouterNetworkRESTAdapter struct {
	inputadapter.BaseRouterNetworkAdapter
}

func NewRouterNetworkRESTAdapter(
	routerNetworkUseCase usecases.RouterNetworkUseCase,
) RouterNetworkRESTAdapter {
	return RouterNetworkRESTAdapter{
		BaseRouterNetworkAdapter: inputadapter.NewBaseRouterNetworkAdapter(routerNetworkUseCase),
	}
}

func (a RouterNetworkRESTAdapter) HandleAddNetwork(w http.ResponseWriter, r *http.Request) {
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

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(mappers.RouterJSONFileMapper{}.ToJSON(router)); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}
