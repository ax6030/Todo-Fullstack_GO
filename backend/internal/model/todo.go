package model

import "time"

type Todo struct {
	ID        int       `db:"id"         json:"id"`
	Title     string    `db:"title"      json:"title"`
	Status    string    `db:"status"     json:"status"`
	CreatedAt time.Time `db:"created_at" json:"created_at"`
	UpdatedAt time.Time `db:"updated_at" json:"updated_at"`
}

type CreateTodoRequest struct {
	Title string `json:"title" binding:"required,min=1,max=255"`
}

type UpdateTodoRequest struct {
	Title  *string `json:"title"  binding:"omitempty,min=1,max=255"`
	Status *string `json:"status" binding:"omitempty,oneof=active done"`
}
