package app

import (
	"13-Dependency-Injection/restapi/middleware"
	"net/http"
)

func NewServer(authMiddleware *middleware.AuthMiddleware) *http.Server {
	return &http.Server{
		Addr:    "localhost:8181",
		Handler: authMiddleware,
	}
}
