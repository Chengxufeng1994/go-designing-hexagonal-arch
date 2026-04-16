package converter

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"topologyinventory/internal/domain/valueobject"
)

func IDFromPath(r *http.Request, name string) (valueobject.ID, error) {
	return valueobject.NewID(chi.URLParam(r, name))
}
