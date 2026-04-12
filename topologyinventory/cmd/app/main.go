package main

import (
	"log"
	"net/http"
	"topologyinventory/internal/bootstrap"
)

func main() {
	app, err := bootstrap.NewApp(bootstrap.Config{})
	if err != nil {
		log.Fatal(err)
	}

	log.Fatal(http.ListenAndServe(app.Config.HTTPAddr, app.Handler))
}
