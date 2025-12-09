package routes

import (
	"golang/handler"
	"golang/middleware"
	"net/http"
)

func InitialRoutes() {
	http.Handle("/api/argogiri/initialGuest",
		middleware.AuthMiddleware(http.HandlerFunc(handler.InitialUserHandler)),
	)
}
