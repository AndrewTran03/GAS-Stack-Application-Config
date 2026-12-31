package main

import (
	"context"
	"log/slog"
	"os"

	server "github.com/AndrewTran03/GAS-Stack-Application-Config/server/api/v1/routes"
	"github.com/AndrewTran03/GAS-Stack-Application-Config/server/internal/services/log"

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
	ctx := context.Background()
	log.Info(ctx, "Starting Gin server", slog.String("url", "http://localhost:5001"))
	log.Info(ctx, "Swagger docs available", slog.String("url", "http://localhost:5001/docs/swagger/index.html"))

	if isOtelTracingEnabled() {
		log.Info(
			ctx,
			"OTel Tracing IS enabled",
			slog.Bool("'ENABLE_OTEL_TRACING' env. var", isOtelTracingEnabled()),
		)
	} else {
		log.Warn(
			ctx,
			"OTel Tracing IS NOT enabled",
			slog.Bool("'ENABLE_OTEL_TRACING' env. var", isOtelTracingEnabled()),
		)
	}

	router := server.SetupAndRegisterAPIRoutes()
	if err := router.Run(":5001"); err != nil {
		log.Error(ctx, "Server failed to start", slog.String("error", err.Error()))
		os.Exit(1)
	}
}

func isOtelTracingEnabled() bool {
	return os.Getenv("ENABLE_OTEL_TRACING") == "true"
}
