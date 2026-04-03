package input

import (
	outputport "davivieira/internal/application/ports/output"
	"davivieira/internal/domain"
)

type RouterViewInputPort struct {
	outputPort outputport.RouterViewOutputPort
}

func NewRouterViewInputPort(outputPort outputport.RouterViewOutputPort) RouterViewInputPort {
	return RouterViewInputPort{outputPort: outputPort}
}

func (p RouterViewInputPort) GetRouters(predicate domain.RouterPredicate) ([]domain.Router, error) {
	routers, err := p.outputPort.FetchRouters()
	if err != nil {
		return nil, err
	}

	return domain.RetrieveRouter(routers, predicate), nil
}
