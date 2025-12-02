package main

import (
	"github.com/xcode145/nine2-excercise/handler"
	"gofr.dev/pkg/gofr"
)

func main() {
	app := gofr.New()

	app.GET("/public-api/listings", handler.GetPublicPropertyListingHandler)
	app.POST("/public-api/listings", handler.PostPublicListingHandler)
	app.POST("/public-api/users", handler.PostPublicUserHandler)

	app.Run()
}
