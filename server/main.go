package main

import (
	"log"

	server "github.com/AndrewTran03/GAS-Stack-Application-Config/server/api/v1/routes"

	// Swagger
	_ "github.com/AndrewTran03/GAS-Stack-Application-Config/server/docs/swagger" // generated docs
)

// @title GAS Stack Application API
// @version 1.0
// @description This is the API for the GAS Stack Application.
// @termsOfService http://swagger.io/terms/

// @contact.name Andrew Tran
// @contact.url http://github.com/AndrewTran03
// @contact.email your_email@example.com

// @license.name MIT
// @license.url https://opensource.org/licenses/MIT

// @host localhost:5001
// @BasePath /api/v1
func main() {
	log.Println("Starting Gin server on http://localhost:5001")
	log.Println("Swagger docs available at 'http://localhost:5001/docs/swagger/index.html'")
	router := server.SetupAndRegisterAPIRoutes()
	if err := router.Run(":5001"); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}
