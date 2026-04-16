package bootstrap

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/render"
	httpSwagger "github.com/swaggo/http-swagger/v2"
	_ "topologyinventory/docs/swagger"
	inputport "topologyinventory/internal/application/ports/input"
	inputrest "topologyinventory/internal/framework/adapters/input/rest"
	inputwebsocket "topologyinventory/internal/framework/adapters/input/websocket"
	outputkafka "topologyinventory/internal/framework/adapters/output/kafka"
	outputsqlite "topologyinventory/internal/framework/adapters/output/sqlite"
)

type App struct {
	Config  Config
	Handler http.Handler
}

func NewApp(cfg Config) (App, error) {
	cfg = cfg.withDefaults()

	var (
		sqliteStore *outputsqlite.SQLiteStore
		err         error
	)
	if cfg.SQLitePath == "" {
		sqliteStore, err = outputsqlite.NewSQLiteStore()
	} else {
		sqliteStore, err = outputsqlite.NewSQLiteStoreForPath(cfg.SQLitePath)
	}
	if err != nil {
		return App{}, err
	}

	routerManagementSQLiteAdapter := outputsqlite.NewRouterManagementSQLiteAdapter(sqliteStore)
	switchManagementSQLiteAdapter := outputsqlite.NewSwitchManagementSQLiteAdapter(sqliteStore)

	routerInputPort := inputport.NewRouterManagementInputPort(routerManagementSQLiteAdapter)
	switchInputPort := inputport.NewSwitchManagementInputPort(switchManagementSQLiteAdapter)
	networkInputPort := inputport.NewNetworkManagementInputPort(routerManagementSQLiteAdapter)

	websocketInputAdapter := inputwebsocket.NewNotifyEventWebSocketAdapter()
	routerManagementAdapter := inputrest.NewRouterManagementAdapter(routerInputPort)
	switchManagementAdapter := inputrest.NewSwitchManagementAdapter(
		switchInputPort,
		routerInputPort,
	)
	networkManagementAdapter := inputrest.NewNetworkManagementAdapter(
		networkInputPort,
		switchInputPort,
	)

	router := chi.NewRouter()
	router.Use(middleware.RequestID)
	router.Use(middleware.Logger)
	router.Use(middleware.Recoverer)
	router.Use(middleware.URLFormat)
	router.Use(render.SetContentType(render.ContentTypeJSON))
	router.Route("/router", func(r chi.Router) {
		routerManagementAdapter.MountRoutes(r)
	})
	router.Route("/switch", func(r chi.Router) {
		switchManagementAdapter.MountRoutes(r)
	})
	router.Route("/network", func(r chi.Router) {
		networkManagementAdapter.MountRoutes(r)
	})
	router.HandleFunc("/events", websocketInputAdapter.HandleConnections)
	router.Get("/swagger/*", httpSwagger.Handler(
		httpSwagger.URL("/swagger/doc.json"),
	))

	_ = outputkafka.NewNotifyEventKafkaAdapter(
		outputkafka.DefaultConfig(),
		websocketInputAdapter,
	)

	return App{Config: cfg, Handler: router}, nil
}
