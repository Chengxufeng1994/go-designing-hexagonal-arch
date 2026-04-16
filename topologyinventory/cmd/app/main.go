package main

import (
	"log"
	"net/http"
	"topologyinventory/internal/bootstrap"
)

// @title Topology Inventory API
// @version 1.0
// @description Topology inventory management API.
// @BasePath /
func main() {
	app, err := bootstrap.NewApp(bootstrap.Config{})
	if err != nil {
		log.Fatal(err)
	}

	log.Fatal(http.ListenAndServe(app.Config.HTTPAddr, app.Handler))
}
