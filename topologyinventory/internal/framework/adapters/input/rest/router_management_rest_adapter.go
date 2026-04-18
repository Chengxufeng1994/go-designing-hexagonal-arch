package rest

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"topologyinventory/internal/application/usecases"
	"topologyinventory/internal/domain/inventorycore/entity"
	"topologyinventory/internal/domain/valueobject"
	restconverter "topologyinventory/internal/framework/adapters/input/rest/converter"
	routerrequest "topologyinventory/internal/framework/adapters/input/rest/request/router"
)

type RouterManagementAdapter struct {
	routerManagementUseCase usecases.RouterManagementUseCase
}

func NewRouterManagementAdapter(
	routerManagementUseCase usecases.RouterManagementUseCase,
) RouterManagementAdapter {
	return RouterManagementAdapter{
		routerManagementUseCase: routerManagementUseCase,
	}
}

func (a RouterManagementAdapter) MountRoutes(r chi.Router) {
	r.Get("/get-router-status", a.GetRouterStatus)
	r.Get("/{id}", a.RetrieveRouter)
	r.Delete("/{id}", a.RemoveRouter)
	r.Post("/", a.CreateRouter)
	r.Post("/{routerId}/to/{coreRouterId}", a.AddRouterToCoreRouter)
	r.Delete("/{routerId}/from/{coreRouterId}", a.RemoveRouterFromCoreRouter)
	r.Post("/changeLocation/{routerId}", a.ChangeLocation)
}

// RetrieveRouter godoc
// @Summary Retrieve a router
// @Description Retrieve a router from the network inventory
// @Tags router
// @Produce json
// @Param id path string true "Router ID"
// @Success 200 {object} entity.RouterBase
// @Failure 400 {string} string
// @Router /router/{id} [get]
func (a RouterManagementAdapter) RetrieveRouter(w http.ResponseWriter, r *http.Request) {
	routerID, err := restconverter.IDFromPath(r, "id")
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	router, err := a.routerManagementUseCase.RetrieveRouter(routerID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if err := json.NewEncoder(w).Encode(router); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

// RemoveRouter godoc
// @Summary Remove a router
// @Description Remove a router from the network inventory
// @Tags router
// @Produce json
// @Param id path string true "Router ID"
// @Success 200 {object} entity.RouterBase
// @Failure 400 {string} string
// @Router /router/{id} [delete]
func (a RouterManagementAdapter) RemoveRouter(w http.ResponseWriter, r *http.Request) {
	routerID, err := restconverter.IDFromPath(r, "id")
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	router, err := a.routerManagementUseCase.RemoveRouter(routerID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if err := json.NewEncoder(w).Encode(router); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

// CreateRouter godoc
// @Summary Create router
// @Description Create and persist a new router on the network inventory
// @Tags router
// @Accept json
// @Produce json
// @Param router body router.CreateRouter true "Create Router"
// @Success 200 {object} entity.RouterBase
// @Failure 400 {string} string
// @Router /router/ [post]
func (a RouterManagementAdapter) CreateRouter(w http.ResponseWriter, r *http.Request) {
	var createRouter routerrequest.CreateRouter
	err := json.NewDecoder(r.Body).Decode(&createRouter)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	ip, err := valueobject.NewIP(createRouter.IP)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	router, err := a.routerManagementUseCase.CreateRouter(
		valueobject.ID{},
		createRouter.Vendor,
		createRouter.Model,
		ip,
		createRouter.Location,
		createRouter.RouterType,
	)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	persistedRouter, err := a.routerManagementUseCase.PersistRouter(router)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if err := json.NewEncoder(w).Encode(persistedRouter); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

// AddRouterToCoreRouter godoc
// @Summary Add router to core router
// @Description Add a router into a core router
// @Tags router
// @Produce json
// @Param routerId path string true "Router ID"
// @Param coreRouterId path string true "Core Router ID"
// @Success 200 {object} entity.CoreRouter
// @Failure 400 {string} string
// @Router /router/{routerId}/to/{coreRouterId} [post]
func (a RouterManagementAdapter) AddRouterToCoreRouter(w http.ResponseWriter, r *http.Request) {
	routerID, err := restconverter.IDFromPath(r, "routerId")
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	coreRouterID, err := restconverter.IDFromPath(r, "coreRouterId")
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	router, err := a.routerManagementUseCase.RetrieveRouter(routerID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	rawCoreRouter, err := a.routerManagementUseCase.RetrieveRouter(coreRouterID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	coreRouter, ok := rawCoreRouter.(entity.CoreRouter)
	if !ok {
		http.Error(w, "router is not a core router", http.StatusBadRequest)
		return
	}

	updatedCoreRouter, err := a.routerManagementUseCase.AddRouterToCoreRouter(router, coreRouter)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if err := json.NewEncoder(w).Encode(updatedCoreRouter); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

// RemoveRouterFromCoreRouter godoc
// @Summary Remove router from core router
// @Description Remove a router from a core router
// @Tags router
// @Produce json
// @Param routerId path string true "Router ID"
// @Param coreRouterId path string true "Core Router ID"
// @Success 200 {object} entity.RouterBase
// @Failure 400 {string} string
// @Router /router/{routerId}/from/{coreRouterId} [delete]
func (a RouterManagementAdapter) RemoveRouterFromCoreRouter(
	w http.ResponseWriter,
	r *http.Request,
) {
	routerID, err := restconverter.IDFromPath(r, "routerId")
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	coreRouterID, err := restconverter.IDFromPath(r, "coreRouterId")
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	router, err := a.routerManagementUseCase.RetrieveRouter(routerID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	rawCoreRouter, err := a.routerManagementUseCase.RetrieveRouter(coreRouterID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	coreRouter, ok := rawCoreRouter.(entity.CoreRouter)
	if !ok {
		http.Error(w, "router is not a core router", http.StatusBadRequest)
		return
	}

	removedRouter, err := a.routerManagementUseCase.RemoveRouterFromCoreRouter(router, coreRouter)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if err := json.NewEncoder(w).Encode(removedRouter); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

// ChangeLocation godoc
// @Summary Change router location
// @Description Change the location of a router
// @Tags router
// @Accept json
// @Produce json
// @Param routerId path string true "Router ID"
// @Param location body router.LocationChange true "Location Change"
// @Success 200 {object} entity.RouterBase
// @Failure 400 {string} string
// @Router /router/changeLocation/{routerId} [post]
func (a RouterManagementAdapter) ChangeLocation(w http.ResponseWriter, r *http.Request) {
	routerID, err := restconverter.IDFromPath(r, "routerId")
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	var locationChange routerrequest.LocationChange
	if err := json.NewDecoder(r.Body).Decode(&locationChange); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	router, err := a.routerManagementUseCase.RetrieveRouter(routerID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	updatedRouter, err := a.routerManagementUseCase.ChangeLocation(router, locationChange.MapToDomain())
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if err := json.NewEncoder(w).Encode(updatedRouter); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

// GetRouterStatus godoc
// @Summary Get router status
// @Description Get router status
// @Tags router
// @Produce plain
// @Success 200 {string} string
// @Router /router/get-router-status [get]
func (a RouterManagementAdapter) GetRouterStatus(w http.ResponseWriter, r *http.Request) {
	if err := json.NewEncoder(w).Encode(a.routerManagementUseCase.GetRouterStatus()); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}
