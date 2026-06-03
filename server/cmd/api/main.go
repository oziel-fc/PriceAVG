package main

import (
	"log"
	"net/http"

	"server/internal/database"
	"server/internal/handlers"
	"server/internal/repositories"
	"server/internal/services"
)

func main() {
	db, err := database.Connect()
	if err != nil {
		log.Fatal(err)
	}

	userRepo := repositories.NewUserRepository(db)
	userService := services.NewUserService(userRepo)
	userHandler := handlers.NewUserHandler(userService)

	http.HandleFunc("/users", userHandler.Create)

	log.Println("Servidor iniciado na porta 8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}