package main

import (
	"golang/config"
	"golang/routes"
	"golang/service"
	"log"
	"net/http"
)

func main() {
	// connect DB
	config.ConnectDB()

	// berikan DB ke service
	service.SetDB(config.DB)

	// routes auth
	routes.AuthRoutes()

	routes.InitialRoutes()

	log.Println("Server running on port 8081 ...")
	http.ListenAndServe(":8081", nil)
}
