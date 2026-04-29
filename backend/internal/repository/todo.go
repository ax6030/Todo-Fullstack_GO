package repository

import (
	"errors"
	"fmt"

	"github.com/ax6030/todo-fullstack/internal/model"
	"github.com/jmoiron/sqlx"
)

var ErrNotFound = errors.New("not found")

type TodoRepository struct {
	db *sqlx.DB
}

func NewTodoRepository(db *sqlx.DB) *TodoRepository {
	return &TodoRepository{db: db}
}

func (r *TodoRepository) GetAll(status string) ([]model.Todo, error) {
	var todos []model.Todo
	var err error
	if status != "" {
		err = r.db.Select(&todos, "SELECT * FROM todos WHERE status = ? ORDER BY created_at DESC", status)
	} else {
		err = r.db.Select(&todos, "SELECT * FROM todos ORDER BY created_at DESC")
	}
	if err != nil {
		return nil, fmt.Errorf("get all todos: %w", err)
	}
	if todos == nil {
		todos = []model.Todo{}
	}
	return todos, nil
}

func (r *TodoRepository) GetByID(id int) (*model.Todo, error) {
	var todo model.Todo
	err := r.db.Get(&todo, "SELECT * FROM todos WHERE id = ?", id)
	if err != nil {
		if err.Error() == "sql: no rows in result set" {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("get todo by id: %w", err)
	}
	return &todo, nil
}

func (r *TodoRepository) Create(title string) (*model.Todo, error) {
	result, err := r.db.Exec(
		"INSERT INTO todos (title, status) VALUES (?, 'active')", title,
	)
	if err != nil {
		return nil, fmt.Errorf("create todo: %w", err)
	}
	id, err := result.LastInsertId()
	if err != nil {
		return nil, fmt.Errorf("get last insert id: %w", err)
	}
	return r.GetByID(int(id))
}

func (r *TodoRepository) Update(id int, req model.UpdateTodoRequest) (*model.Todo, error) {
	if _, err := r.GetByID(id); err != nil {
		return nil, err
	}
	if req.Title != nil {
		if _, err := r.db.Exec("UPDATE todos SET title = ? WHERE id = ?", *req.Title, id); err != nil {
			return nil, fmt.Errorf("update title: %w", err)
		}
	}
	if req.Status != nil {
		if _, err := r.db.Exec("UPDATE todos SET status = ? WHERE id = ?", *req.Status, id); err != nil {
			return nil, fmt.Errorf("update status: %w", err)
		}
	}
	return r.GetByID(id)
}

func (r *TodoRepository) Delete(id int) error {
	result, err := r.db.Exec("DELETE FROM todos WHERE id = ?", id)
	if err != nil {
		return fmt.Errorf("delete todo: %w", err)
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("rows affected: %w", err)
	}
	if rows == 0 {
		return ErrNotFound
	}
	return nil
}
