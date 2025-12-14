package main

import (
	"context"

	"github.com/gofiber/fiber/v2"
)

type User struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

func CreateUser(c *fiber.Ctx) error {
	var user User
	if err := c.BodyParser(&user); err != nil {

		return c.Status(400).JSON(fiber.Map{"error": "Invalid request"})
	}

	_, err := DB.Exec(context.Background(),
		"INSERT INTO users(name,email) Values($1,$2)", user.Name, user.Email)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to create user"})
	}
	return c.Status(200).JSON(fiber.Map{"message": "User created successfully"})
}

func UpdateUser(c *fiber.Ctx) error {
	var user User
	if err:= c.BodyParser(&user); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request"})
	}
	_,err := DB.Exec(context.Background(),
	("UPDATE users SET name=$1, email =$2 where id= $3"), user.Name, user.Email, user.ID)
	if err != nil {
		return c.Status(500).JSON (fiber.Map{"error": "Failed to update user"})
	}
	return c.Status(200).JSON(fiber.Map{"message": "User updated successfully"})
}

func GetAllUsers(c *fiber.Ctx) error {
	rows, err := DB.Query(context.Background(),
		"SELECT id, name, email FROM users",
	)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to fetch users"})
	}
	defer rows.Close()

	users := []User{}

	for rows.Next() {
		var user User
		err := rows.Scan(&user.ID, &user.Name, &user.Email)
		if err != nil {
			return c.Status(500).JSON(fiber.Map{"error": "Error scanning user"})
		}
		users = append(users, user)
	}

	return c.Status(200).JSON(users)
}


