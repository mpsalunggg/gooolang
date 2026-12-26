package simple

type FooRepository struct{}

func NewFooRepisotory() *FooRepository { return &FooRepository{} }

type FooService struct {
	FooRepository *FooRepository
}

func NewFooService(r *FooRepository) *FooService {
	return &FooService{FooRepository: r}
}
