package main

import (
	"github.com/xcode145/nine2-excercise/handler"
	"github.com/xcode145/nine2-excercise/migrations"
	"gofr.dev/pkg/gofr"
)

type Listing struct {
	ID          int64  `json:"id"`
	UserID      int64  `json:"user_id"`
	Price       int    `json:"price"`
	ListingType string `json:"listing_type"`
	CreatedAt   int64  `json:"created_at"`
	UpdatedAt   int64  `json:"updated_at"`
}

func main() {
	app := gofr.New()

	// Migrations -----------------------------------------------------------
	app.Migrate(migrations.UsersTableAll())
	// -------------------------------------------------------------------

	app.GET("/users", handler.GetAllUsersHandler)
	app.GET("/users/{id}", handler.GetUsersByIDHandler)
	app.POST("/users", handler.CreateUserHandler)

	app.Run()
}
