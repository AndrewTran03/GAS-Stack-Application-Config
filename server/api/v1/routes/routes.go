package routes

import (
	"time"

	"github.com/jmoiron/sqlx"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"

	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

type RouteGroupRegister func(*gin.RouterGroup, *sqlx.DB)

func SetupAndRegisterAPIRoutes() *gin.Engine {
	gin.SetMode(gin.ReleaseMode)

	router := gin.Default()
	router.RedirectTrailingSlash = true

	router.Use(cors.New(cors.Config{
		AllowOrigins: []string{
			"http://localhost:4200", // Angular
			"http://localhost:3000",
		},
		AllowMethods: []string{
			"GET", "POST", "PUT", "DELETE", "OPTIONS",
		},
		AllowHeaders: []string{
			"Origin",

			"Content-Type",
			"Accept",
			"Authorization",
		},
		ExposeHeaders: []string{
			"Content-Length",
		},
		// AllowCredentials: true, // ONLY if using cookies/auth
		MaxAge: 12 * time.Hour,
	}))

	router.GET("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "pong",
		})
	})

	// Swagger API Route Registration
	registerSwaggerRoutes(router)

	// All (Other) API Route Registration
	registerAllAPIRoutes(router)

	return router
}

func registerSwaggerRoutes(router *gin.Engine) {
	router.GET("/docs/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
}
