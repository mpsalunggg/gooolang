package repository

import (
	"13-Dependency-Injection/restapi/helper"
	"13-Dependency-Injection/restapi/model/domain"
	"context"
	"database/sql"
	"errors"
)

type ProductRepositoryImpl struct{}

func NewProductRepository() *ProductRepositoryImpl {
	return &ProductRepositoryImpl{}
}

func (r *ProductRepositoryImpl) Save(ctx context.Context, tx *sql.Tx, product domain.Product) domain.Product {
	query := "INSERT INTO products(name, price, category_id) VALUES (?, ?, ?)"
	result, err := tx.ExecContext(ctx, query, product.Name, product.Price, product.CategoryId)
	helper.PanicIfError(err)

	id, err := result.LastInsertId()
	helper.PanicIfError(err)

	product.Id = int(id)
	return product
}

func (r *ProductRepositoryImpl) Update(ctx context.Context, tx *sql.Tx, product domain.Product) domain.Product {
	query := "UPDATE products SET name = ?, price = ?, category_id = ? WHERE id = ?"
	_, err := tx.ExecContext(ctx, query, product.Name, product.Price, product.CategoryId, product.Id)
	helper.PanicIfError(err)
	return product
}

func (r *ProductRepositoryImpl) Delete(ctx context.Context, tx *sql.Tx, product domain.Product) {
	_, err := tx.ExecContext(ctx, "DELETE FROM products WHERE id = ?", product.Id)
	helper.PanicIfError(err)
}

func (r *ProductRepositoryImpl) FindById(ctx context.Context, tx *sql.Tx, productId int) (domain.Product, error) {
	product := domain.Product{}
	query := "SELECT id, name, price, category_id FROM products WHERE id = ?"
	err := tx.QueryRowContext(ctx, query, productId).
		Scan(&product.Id, &product.Name, &product.Price, &product.CategoryId)
	if errors.Is(err, sql.ErrNoRows) {
		return product, errors.New("product is not found")
	}
	helper.PanicIfError(err)
	return product, nil
}

func (r *ProductRepositoryImpl) FindAll(ctx context.Context, tx *sql.Tx) []domain.Product {
	rows, err := tx.QueryContext(ctx, "SELECT id, name, price, category_id FROM products")
	helper.PanicIfError(err)
	defer rows.Close()

	var products []domain.Product
	for rows.Next() {
		product := domain.Product{}
		err := rows.Scan(&product.Id, &product.Name, &product.Price, &product.CategoryId)
		helper.PanicIfError(err)
		products = append(products, product)
	}
	helper.PanicIfError(rows.Err())
	return products
}
