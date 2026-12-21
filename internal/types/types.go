package types

type Student struct {
	ID    int64
	Name  string `validate:"required"`
	Email string `validate:"required"`
	Age   int    `validate:"required"`
}

type Response struct {
	Status string
	Error  string
}

type Storage interface {
	CreateStudent(name string, email string, age int) (int64, error)
}
