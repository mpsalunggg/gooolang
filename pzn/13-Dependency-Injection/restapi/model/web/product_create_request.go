package web

type ProductCreateRequest struct {
	Name       string `json:"name" validate:"required,max=200"`
	Price      int    `json:"price" validate:"gt=0"`
	CategoryId int    `json:"categoryId" validate:"required"`
}
