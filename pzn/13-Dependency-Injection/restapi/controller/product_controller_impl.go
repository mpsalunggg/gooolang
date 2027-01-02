package controller

import (
	"13-Dependency-Injection/restapi/helper"
	"13-Dependency-Injection/restapi/model/web"
	"13-Dependency-Injection/restapi/service"
	"net/http"
	"strconv"

	"github.com/julienschmidt/httprouter"
)

type ProductControllerImpl struct {
	ProductService service.ProductService
}

func NewProductController(productService service.ProductService) *ProductControllerImpl {
	return &ProductControllerImpl{ProductService: productService}
}

func productId(params httprouter.Params) int {
	id, err := strconv.Atoi(params.ByName("productId"))
	helper.PanicIfError(err)
	return id
}

func writeOK(w http.ResponseWriter, data interface{}) {
	helper.WriteToResponseBody(w, web.WebResponse{Code: 200, Status: "OK", Data: data})
}

func (c *ProductControllerImpl) Create(w http.ResponseWriter, r *http.Request, params httprouter.Params) {
	request := web.ProductCreateRequest{}
	helper.ReadFromRequestBody(r, &request)
	writeOK(w, c.ProductService.Create(r.Context(), request))
}

func (c *ProductControllerImpl) Update(w http.ResponseWriter, r *http.Request, params httprouter.Params) {
	request := web.ProductUpdateRequest{}
	helper.ReadFromRequestBody(r, &request)
	request.Id = productId(params)
	writeOK(w, c.ProductService.Update(r.Context(), request))
}

func (c *ProductControllerImpl) Delete(w http.ResponseWriter, r *http.Request, params httprouter.Params) {
	c.ProductService.Delete(r.Context(), productId(params))
	writeOK(w, nil)
}

func (c *ProductControllerImpl) FindById(w http.ResponseWriter, r *http.Request, params httprouter.Params) {
	writeOK(w, c.ProductService.FindById(r.Context(), productId(params)))
}

func (c *ProductControllerImpl) FindAll(w http.ResponseWriter, r *http.Request, params httprouter.Params) {
	writeOK(w, c.ProductService.FindAll(r.Context()))
}
