package app

import (
	"13-Dependency-Injection/restapi/middleware"
	"net/http"
)

func NewServer(config *ServerConfig, authMiddleware *middleware.AuthMiddleware) *http.Server {
	return &http.Server{
		Addr:    config.Addr,
		Handler: authMiddleware,
	}
}
