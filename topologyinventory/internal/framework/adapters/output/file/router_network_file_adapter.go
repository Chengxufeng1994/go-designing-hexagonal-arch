package file

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"sync"

	outputport "topologyinventory/internal/application/ports/output"
	"topologyinventory/internal/domain/entity"
	"topologyinventory/internal/domain/valueobject"
	jsondto "topologyinventory/internal/framework/adapters/output/file/json"
	"topologyinventory/internal/framework/adapters/output/file/mappers"
)

var ErrRouterNotFound = errors.New("router not found")

var _ outputport.RouterNetworkOutputPort = (*RouterNetworkFileAdapter)(nil)

var (
	routerNetworkFileAdapterInstance *RouterNetworkFileAdapter
	routerNetworkFileAdapterOnce     sync.Once
)

type RouterNetworkFileAdapter struct {
	filePath string
}

func NewRouterNetworkFileAdapter() *RouterNetworkFileAdapter {
	routerNetworkFileAdapterOnce.Do(func() {
		routerNetworkFileAdapterInstance = newRouterNetworkFileAdapter(inventoryPath())
	})

	return routerNetworkFileAdapterInstance
}

func newRouterNetworkFileAdapter(path string) *RouterNetworkFileAdapter {
	return &RouterNetworkFileAdapter{filePath: path}
}

func (a *RouterNetworkFileAdapter) FetchRouterByID(
	routerID valueobject.ID,
) (entity.EdgeRouter, error) {
	routers, err := a.loadRouters()
	if err != nil {
		return entity.EdgeRouter{}, err
	}

	return findRouterByID(routers, routerID)
}

func (a *RouterNetworkFileAdapter) PersistRouter(router entity.EdgeRouter) error {
	routerJSONs, err := a.loadRouterJSONs()
	if err != nil {
		return err
	}

	return a.writeRouterJSONs(upsertRouterJSON(routerJSONs, router))
}

func (a *RouterNetworkFileAdapter) loadRouters() ([]entity.EdgeRouter, error) {
	routerJSONs, err := a.loadRouterJSONs()
	if err != nil {
		return nil, err
	}

	routers := make([]entity.EdgeRouter, 0, len(routerJSONs))
	mapper := mappers.RouterJSONFileMapper{}
	for _, routerJSON := range routerJSONs {
		router, err := mapper.ToDomain(routerJSON)
		if err != nil {
			return nil, err
		}

		routers = append(routers, router)
	}

	return routers, nil
}

func (a *RouterNetworkFileAdapter) loadRouterJSONs() ([]jsondto.Router, error) {
	if err := ensureRuntimeInventoryFile(a.filePath); err != nil {
		return nil, err
	}

	content, err := os.ReadFile(a.filePath)
	if err != nil {
		return nil, err
	}

	var routers []jsondto.Router
	if err := json.Unmarshal(content, &routers); err != nil {
		return nil, err
	}

	return routers, nil
}

func ensureRuntimeInventoryFile(path string) error {
	if _, err := os.Stat(path); err == nil {
		return nil
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}

	content, err := os.ReadFile(inventoryExamplePath())
	if err != nil {
		return err
	}

	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}

	return os.WriteFile(path, content, 0o600)
}

func (a *RouterNetworkFileAdapter) writeRouterJSONs(routerJSONs []jsondto.Router) error {
	content, err := json.MarshalIndent(routerJSONs, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(a.filePath, append(content, '\n'), 0o600)
}

func findRouterByID(
	routers []entity.EdgeRouter,
	routerID valueobject.ID,
) (entity.EdgeRouter, error) {
	for _, router := range routers {
		if router.ID.String() == routerID.String() {
			return router, nil
		}
	}

	return entity.EdgeRouter{}, ErrRouterNotFound
}

func upsertRouterJSON(routerJSONs []jsondto.Router, router entity.EdgeRouter) []jsondto.Router {
	routerJSON := mappers.RouterJSONFileMapper{}.ToJSON(router)
	for index, existing := range routerJSONs {
		if existing.RouterID == router.ID.String() {
			routerJSONs[index] = routerJSON
			return routerJSONs
		}
	}

	return append(routerJSONs, routerJSON)
}

func inventoryPath() string {
	_, filename, _, _ := runtime.Caller(0)
	return filepath.Join(
		filepath.Dir(filename),
		"..", "..", "..", "..", "..",
		"data",
		"inventory.json",
	)
}

func inventoryExamplePath() string {
	_, filename, _, _ := runtime.Caller(0)
	return filepath.Join(
		filepath.Dir(filename),
		"..", "..", "..", "..", "..",
		"data",
		"inventory.example.json",
	)
}
