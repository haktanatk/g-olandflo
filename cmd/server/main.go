package main

import (
	"log"

	"baglanti/go-fiber-router/internal/router"
	"database/sql"
	_ "github.com/go-sql-driver/mysql"
	"github.com/gofiber/fiber/v2"
)

func main() {

	dsn := "laravel:secret@tcp(127.0.0.1:3306)/laravel"
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	app := fiber.New()

	router.SetupRoutes(app, db)

	log.Fatal(app.Listen(":3031"))
}
