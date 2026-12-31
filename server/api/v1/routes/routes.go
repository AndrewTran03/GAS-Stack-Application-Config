package routes

import (
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/jmoiron/sqlx"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

type RouteGroupRegister func(*gin.RouterGroup, *sqlx.DB)

func newBaseRouter() *gin.Engine {
	gin.SetMode(gin.ReleaseMode)

	router := gin.Default()
	router.RedirectTrailingSlash = true

	router.Use(cors.New(cors.Config{
		AllowOrigins: []string{
			"http://localhost:4200", // Angular
			"http://localhost:3000",
		},
		AllowMethods: []string{
			"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS",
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
		MaxAge: 12 * time.Hour,
	}))

	router.GET("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "pong",
		})
	})

	registerSwaggerRoutes(router)
	return router
}

func SetupAndRegisterAPIRoutes() *gin.Engine {
	router := newBaseRouter()
	registerAllAPIRoutes(router)
	return router
}

func SetupAndRegisterAPIRoutesWithDB(sqlDBConn *sqlx.DB) *gin.Engine {
	router := newBaseRouter()
	registerAllAPIRoutesWithDB(router, sqlDBConn)
	return router
}

func registerSwaggerRoutes(router *gin.Engine) {
	router.GET("/docs/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
}
