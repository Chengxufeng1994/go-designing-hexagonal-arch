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
	routerNetworkUseCase usecases.RouterNetworkUseCase,
) RouterNetworkCLIAdapter {
	return RouterNetworkCLIAdapter{
		BaseRouterNetworkAdapter: inputadapter.NewBaseRouterNetworkAdapter(routerNetworkUseCase),
	}
}

func (a RouterNetworkCLIAdapter) HandleAddNetwork(
	reader io.Reader,
	writer io.Writer,
) (entity.Router, error) {
	scanner := bufio.NewScanner(reader)

	routerID, err := promptLine(scanner, writer, "Please inform the Router ID:")
	if err != nil {
		return entity.Router{}, err
	}

	address, err := promptLine(scanner, writer, "Please inform the IP address:")
	if err != nil {
		return entity.Router{}, err
	}

	name, err := promptLine(scanner, writer, "Please inform the Network Name:")
	if err != nil {
		return entity.Router{}, err
	}

	cidrText, err := promptLine(scanner, writer, "Please inform the CIDR:")
	if err != nil {
		return entity.Router{}, err
	}

	cidr, err := strconv.Atoi(cidrText)
	if err != nil {
		return entity.Router{}, fmt.Errorf("invalid cidr: %w", err)
	}

	router, err := a.BaseRouterNetworkAdapter.AddNetworkToRouter(routerID, address, name, cidr)
	if err != nil {
		return entity.Router{}, err
	}

	if err := json.NewEncoder(writer).Encode(mappers.RouterJSONFileMapper{}.ToJSON(router)); err != nil {
		return entity.Router{}, err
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
