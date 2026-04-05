package file

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"

	outputport "topologyinventory/internal/application/ports/output"
	"topologyinventory/internal/domain/entity"
	"topologyinventory/internal/domain/valueobject"
)

var _ outputport.RouterViewOutputPort = (*RouterViewFileAdapter)(nil)

var (
	routerViewFileAdapterInstance *RouterViewFileAdapter
	routerViewFileAdapterOnce     sync.Once
)

type RouterViewFileAdapter struct {
	filePath string
}

func NewRouterViewFileAdapter() *RouterViewFileAdapter {
	routerViewFileAdapterOnce.Do(func() {
		routerViewFileAdapterInstance = &RouterViewFileAdapter{
			filePath: routerViewFilePath(),
		}
	})

	return routerViewFileAdapterInstance
}

func (a *RouterViewFileAdapter) FetchRelatedRouters() ([]entity.Router, error) {
	file, err := os.Open(a.filePath)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var routers []entity.Router
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		router, err := parseRouterLine(scanner.Text())
		if err != nil {
			return nil, err
		}

		routers = append(routers, router)
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	return routers, nil
}

func routerViewFilePath() string {
	_, filename, _, _ := runtime.Caller(0)
	return filepath.Join(
		filepath.Dir(filename),
		"..", "..", "..", "..", "..",
		"testdata",
		"routers.txt",
	)
}

func parseRouterLine(line string) (entity.Router, error) {
	parts := strings.Split(strings.TrimSpace(line), ";")
	if len(parts) != 2 {
		return entity.Router{}, fmt.Errorf("invalid router line: %q", line)
	}

	routerID, err := valueobject.NewID(parts[0])
	if err != nil {
		return entity.Router{}, err
	}

	routerType, err := valueobject.NewRouterType(parts[1])
	if err != nil {
		return entity.Router{}, err
	}

	return entity.NewRouter(
		routerID,
		valueobject.Vendor(""),
		valueobject.Model(""),
		valueobject.IP{},
		valueobject.Location{},
		routerType,
	), nil
}
