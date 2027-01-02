package web

type ProductUpdateRequest struct {
	Id         int    `json:"-" validate:"required"`
	Name       string `json:"name" validate:"required,max=200"`
	Price      int    `json:"price" validate:"gt=0"`
	CategoryId int    `json:"categoryId" validate:"required"`
}
