package main

import (

	"github.com/gofiber/fiber/v2"
)

func main() {

	ConnectDB()
	app :=fiber.New()

	app.Post("/users", CreateUser)
	app.Post("/users/update", UpdateUser)
	app.Get("/users/getuser", GetAllUsers)
	app.Listen(":3000");
}
