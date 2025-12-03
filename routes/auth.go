package routes

import (
	"golang/handler"
	"net/http"
)

func AuthRoutes() {
	// register
	http.HandleFunc("/register", handler.RegistrasiHandler)
}
