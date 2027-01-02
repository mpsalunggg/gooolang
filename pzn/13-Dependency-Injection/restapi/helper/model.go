package helper

import (
	"13-Dependency-Injection/restapi/model/domain"
	"13-Dependency-Injection/restapi/model/web"
)

func ToCategoryResponse(category domain.Category) web.CategoryResponse {
	return web.CategoryResponse{
		Id:   category.Id,
		Name: category.Name,
	}
}

func ToCategoryResponses(categories []domain.Category) []web.CategoryResponse {
	categoryResponses := []web.CategoryResponse{}

	for _, category := range categories {
		categoryResponses = append(categoryResponses, ToCategoryResponse(category))
	}

	return categoryResponses
}

func ToProductResponse(product domain.Product) web.ProductResponse {
	return web.ProductResponse{
		Id:         product.Id,
		Name:       product.Name,
		Price:      product.Price,
		CategoryId: product.CategoryId,
	}
}

func ToProductResponses(products []domain.Product) []web.ProductResponse {
	productResponse := []web.ProductResponse{}

	for _, product := range products {
		productResponse = append(productResponse, ToProductResponse(product))
	}

	return productResponse
}
