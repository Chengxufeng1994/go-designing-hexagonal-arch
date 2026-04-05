package stdin

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"strconv"

	"topologyinventory/internal/application/usecases"
	"topologyinventory/internal/domain/entity"
	inputadapter "topologyinventory/internal/framework/adapters/input"
	"topologyinventory/internal/framework/adapters/output/file/mappers"
)

type RouterNetworkCLIAdapter struct {
	inputadapter.BaseRouterNetworkAdapter
}

func NewRouterNetworkCLIAdapter(
	routerStore inputadapter.EdgeRouterStore,
	networkManagementUseCase usecases.NetworkManagementUseCase,
) RouterNetworkCLIAdapter {
	return RouterNetworkCLIAdapter{
		BaseRouterNetworkAdapter: inputadapter.NewBaseRouterNetworkAdapter(
			routerStore,
			networkManagementUseCase,
		),
	}
}

func (a RouterNetworkCLIAdapter) HandleAddNetwork(
	reader io.Reader,
	writer io.Writer,
) (entity.EdgeRouter, error) {
	scanner := bufio.NewScanner(reader)

	routerID, err := promptLine(scanner, writer, "Please inform the Router ID:")
	if err != nil {
		return entity.EdgeRouter{}, err
	}

	address, err := promptLine(scanner, writer, "Please inform the IP address:")
	if err != nil {
		return entity.EdgeRouter{}, err
	}

	name, err := promptLine(scanner, writer, "Please inform the Network Name:")
	if err != nil {
		return entity.EdgeRouter{}, err
	}

	cidrText, err := promptLine(scanner, writer, "Please inform the CIDR:")
	if err != nil {
		return entity.EdgeRouter{}, err
	}

	cidr, err := strconv.Atoi(cidrText)
	if err != nil {
		return entity.EdgeRouter{}, fmt.Errorf("invalid cidr: %w", err)
	}

	router, err := a.BaseRouterNetworkAdapter.AddNetworkToRouter(routerID, address, name, cidr)
	if err != nil {
		return entity.EdgeRouter{}, err
	}

	if err := json.NewEncoder(writer).Encode(mappers.RouterJSONFileMapper{}.ToJSON(router)); err != nil {
		return entity.EdgeRouter{}, err
	}

	return router, nil
}

func promptLine(scanner *bufio.Scanner, writer io.Writer, prompt string) (string, error) {
	if _, err := fmt.Fprintln(writer, prompt); err != nil {
		return "", err
	}

	if !scanner.Scan() {
		if err := scanner.Err(); err != nil {
			return "", err
		}

		return "", io.EOF
	}

	return scanner.Text(), nil
}
