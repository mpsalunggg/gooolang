//go:build wireinject
// +build wireinject

package main

import (
	"13-Dependency-Injection/restapi/app"
	"13-Dependency-Injection/restapi/controller"
	"13-Dependency-Injection/restapi/middleware"
	"13-Dependency-Injection/restapi/repository"
	"13-Dependency-Injection/restapi/service"
	"net/http"

	"github.com/google/wire"
	"github.com/julienschmidt/httprouter"
)

var categorySet = wire.NewSet(
	repository.NewCategoryRepository,
	service.NewCategoryService,
	controller.NewCategoryController,
)

func InitializedServer() *http.Server {
	wire.Build(
		app.NewDB,
		app.NewValidator,
		categorySet,
		app.NewRouter,
		wire.Bind(new(http.Handler), new(*httprouter.Router)),
		middleware.NewAuthMiddleware,
		app.NewServer,
	)
	return nil
}
