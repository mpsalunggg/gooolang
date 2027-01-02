package service

import (
	"13-Dependency-Injection/restapi/exception"
	"13-Dependency-Injection/restapi/helper"
	"13-Dependency-Injection/restapi/model/domain"
	"13-Dependency-Injection/restapi/model/web"
	"13-Dependency-Injection/restapi/repository"
	"context"
	"database/sql"

	"github.com/go-playground/validator/v10"
)

type ProductServiceImpl struct {
	ProductRepository  repository.ProductRepository
	CategoryRepository repository.CategoryRepository
	DB                 *sql.DB
	Validate           *validator.Validate
}

func NewProductService(
	productRepository repository.ProductRepository,
	categoryRepository repository.CategoryRepository,
	db *sql.DB,
	validate *validator.Validate,
) *ProductServiceImpl {
	return &ProductServiceImpl{
		ProductRepository:  productRepository,
		CategoryRepository: categoryRepository,
		DB:                 db,
		Validate:           validate,
	}
}

func (s *ProductServiceImpl) findProduct(ctx context.Context, tx *sql.Tx, productId int) domain.Product {
	product, err := s.ProductRepository.FindById(ctx, tx, productId)
	if err != nil {
		panic(exception.NewNotFoundError(err.Error()))
	}
	return product
}

func (s *ProductServiceImpl) checkCategory(ctx context.Context, tx *sql.Tx, categoryId int) {
	_, err := s.CategoryRepository.FindById(ctx, tx, categoryId)
	if err != nil {
		panic(exception.NewNotFoundError(err.Error()))
	}
}

func (s *ProductServiceImpl) Create(ctx context.Context, request web.ProductCreateRequest) web.ProductResponse {
	helper.PanicIfError(s.Validate.Struct(request))

	tx, err := s.DB.Begin()
	helper.PanicIfError(err)
	defer helper.CommitOrRollback(tx)

	s.checkCategory(ctx, tx, request.CategoryId)

	product := s.ProductRepository.Save(ctx, tx, domain.Product{
		Name:       request.Name,
		Price:      request.Price,
		CategoryId: request.CategoryId,
	})
	return helper.ToProductResponse(product)
}

func (s *ProductServiceImpl) Update(ctx context.Context, request web.ProductUpdateRequest) web.ProductResponse {
	helper.PanicIfError(s.Validate.Struct(request))

	tx, err := s.DB.Begin()
	helper.PanicIfError(err)
	defer helper.CommitOrRollback(tx)

	product := s.findProduct(ctx, tx, request.Id)
	s.checkCategory(ctx, tx, request.CategoryId)

	product.Name = request.Name
	product.Price = request.Price
	product.CategoryId = request.CategoryId

	return helper.ToProductResponse(s.ProductRepository.Update(ctx, tx, product))
}

func (s *ProductServiceImpl) Delete(ctx context.Context, productId int) {
	tx, err := s.DB.Begin()
	helper.PanicIfError(err)
	defer helper.CommitOrRollback(tx)

	s.ProductRepository.Delete(ctx, tx, s.findProduct(ctx, tx, productId))
}

func (s *ProductServiceImpl) FindById(ctx context.Context, productId int) web.ProductResponse {
	tx, err := s.DB.Begin()
	helper.PanicIfError(err)
	defer helper.CommitOrRollback(tx)

	return helper.ToProductResponse(s.findProduct(ctx, tx, productId))
}

func (s *ProductServiceImpl) FindAll(ctx context.Context) []web.ProductResponse {
	tx, err := s.DB.Begin()
	helper.PanicIfError(err)
	defer helper.CommitOrRollback(tx)

	return helper.ToProductResponses(s.ProductRepository.FindAll(ctx, tx))
}
