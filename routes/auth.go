package routes

import (
	"golang/handler"
	"net/http"
)

func AuthRoutes() {
	// register
	http.HandleFunc("/api/argogiri/register", handler.RegistrasiHandler)

	// login
	http.HandleFunc("/api/argogiri/login", handler.LoginHandler)
}
