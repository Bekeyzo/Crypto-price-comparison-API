package main

import (
	"log"
	"os"

	"price-compare/handlers"
	"price-compare/middleware"

	"github.com/joho/godotenv"
	"github.com/labstack/echo/v4"
	echomiddleware "github.com/labstack/echo/v4/middleware"
)

func main() {
	godotenv.Load()

	e := echo.New()

	e.Use(middleware.RateLimiter())
	e.Use(echomiddleware.Logger())

	e.GET("/compare/:symbol", handlers.ComparePrice)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Println("Server running on port", port)
	e.Logger.Fatal(e.Start(":" + port))
}
