package handler

import (
	"errors"
	"strconv"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/xcode145/nine2-excercise/models"
	"gofr.dev/pkg/gofr"
)

func GetAllUsersHandler(ctx *gofr.Context) (any, error) {
	page, _ := strconv.Atoi(ctx.Param("page_num"))
	if page == 0 {
		page = 1
	}
	size, _ := strconv.Atoi(ctx.Param("page_size"))
	if size == 0 {
		size = 10
	}

	offset := (page - 1) * size

	rows, err := ctx.SQL.QueryContext(ctx, "SELECT id, name, created_at, updated_at FROM users ORDER BY created_at DESC LIMIT ? OFFSET ?", size, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []models.User
	for rows.Next() {
		var u models.User
		err = rows.Scan(&u.ID, &u.Name, &u.CreatedAt, &u.UpdatedAt)
		if err != nil {
			return nil, err
		}
		users = append(users, u)
	}

	return models.ResponseUser{
		Result: true,
		Data:   users,
	}, nil
}

func GetUsersByIDHandler(ctx *gofr.Context) (any, error) {
	idParam := ctx.PathParam("id")
	id, err := strconv.ParseInt(idParam, 10, 64)
	if err != nil {
		return nil, err
	}

	var u models.User
	err = ctx.SQL.QueryRowContext(ctx, "SELECT id, name, created_at, updated_at FROM users WHERE id = ?", id).
		Scan(&u.ID, &u.Name, &u.CreatedAt, &u.UpdatedAt)

	if err != nil {
		return nil, err
	}

	return models.ResponseUser{
		Result: true,
		Data:   u,
	}, nil
}

func CreateUserHandler(ctx *gofr.Context) (any, error) {
	validate := validator.New()
	var usr models.User
	if err := ctx.Bind(&usr); err != nil {
		ctx.Logger.Errorf("error in binding: %v", err)
		return nil, errors.New("invalid body")
	}

	// Perform validation
	if err := validate.Struct(usr); err != nil {
		return nil, err // Return validation errors
	}
	now := time.Now().UnixMicro()

	res, err := ctx.SQL.ExecContext(ctx, "INSERT INTO users (name, created_at, updated_at) VALUES (?, ?, ?)",
		usr.Name, now, now)

	if err != nil {
		return nil, err
	}

	id, _ := res.LastInsertId()

	return models.ResponseUser{
		Result: true,
		Data: models.User{
			ID:        id,
			Name:      usr.Name,
			CreatedAt: now,
			UpdatedAt: now,
		},
	}, nil
}
