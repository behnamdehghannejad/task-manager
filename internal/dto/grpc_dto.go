package dto

type CreateTaskRequestDto struct {
	UserID      string
	Title       string
	Description string
	Status      string
}
