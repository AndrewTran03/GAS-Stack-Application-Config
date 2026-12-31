package main

import (
	"log/slog"
	"os"

	server "github.com/AndrewTran03/GAS-Stack-Application-Config/server/api/v1/routes"

	// Swagger
	_ "github.com/AndrewTran03/GAS-Stack-Application-Config/server/docs/swagger" // generated docs
)

// main godoc
//
//	@title			GAS Stack Application API
//	@version		1.0
//	@description	This is the API for the GAS Stack Application.
//	@termsOfService	http://swagger.io/terms/
//
//	@contact.name	Andrew Tran
//	@contact.url	http://github.com/AndrewTran03
//	@contact.email	your_email@example.com
//
//	@license.name	MIT
//	@license.url	https://opensource.org/licenses/MIT
//
//	@host			localhost:5001
//	@BasePath		/api/v1
func main() {
	slog.Info("Starting Gin server", "url", "http://localhost:5001")
	slog.Info("Swagger docs available", "url", "http://localhost:5001/docs/swagger/index.html")
	router := server.SetupAndRegisterAPIRoutes()
	if err := router.Run(":5001"); err != nil {
		slog.Error("Server failed to start", "error", err)
		os.Exit(1)
	}
}
