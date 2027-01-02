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

func InitializedServer() (*http.Server, func(), error) {
	wire.Build(
		app.NewConfig,
		wire.FieldsOf(new(*app.Config), "Database", "Server"),
		app.NewDB,
		app.NewValidator,
		categorySet,
		productSet,
		app.NewRouter,
		wire.Bind(new(http.Handler), new(*httprouter.Router)),
		middleware.NewAuthMiddleware,
		app.NewServer,
	)
	return nil, nil, nil
}

var productSet = wire.NewSet(
	repository.NewProductRepository,
	wire.Bind(new(repository.ProductRepository), new(*repository.ProductRepositoryImpl)),
	service.NewProductService,
	wire.Bind(new(service.ProductService), new(*service.ProductServiceImpl)),
	controller.NewProductController,
	wire.Bind(new(controller.ProductController), new(*controller.ProductControllerImpl)),
)
