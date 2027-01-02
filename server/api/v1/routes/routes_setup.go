package routes

import (
	"fmt"

	"github.com/gin-gonic/gin"
	"github.com/jmoiron/sqlx"

	productapi "github.com/AndrewTran03/GAS-Stack-Application-Config/server/api/v1/routes/product"
	spacegridapi "github.com/AndrewTran03/GAS-Stack-Application-Config/server/api/v1/routes/spacegrid"
	products "github.com/AndrewTran03/GAS-Stack-Application-Config/server/internal/product"
	appcontext "github.com/AndrewTran03/GAS-Stack-Application-Config/server/internal/services/context"
	spacegrids "github.com/AndrewTran03/GAS-Stack-Application-Config/server/internal/spacegrid"
)

func registerAllAPIRoutes(router *gin.Engine) {
	dbSQLConn, err := setupSQLDBConnection()
	if err != nil {
		fmt.Printf("Database connection unavailable (%v); falling back to mock DB\n", err)
		dbSQLConn = nil
	}

	registerAllAPIRoutesWithDB(router, dbSQLConn)
}

func registerAllAPIRoutesWithDB(router *gin.Engine, dbSQLConn *sqlx.DB) {
	apiV1Group := router.Group("/api/v1")

	routeGroups := []RouteGroupRegister{
		registerProductRoutes,
		registerSpaceGridRoutes,
	}
	for _, register := range routeGroups {
		register(apiV1Group, dbSQLConn)
	}
}

func registerProductRoutes(router *gin.RouterGroup, sqlDBConn *sqlx.DB) {
	var productDL products.ProductDL
	if sqlDBConn == nil {
		fmt.Println("Falling back to using mock DB data for Product Routes")
		productDL = products.NewProductDLMock()
	} else {
		productDL = products.NewProductDL(sqlDBConn)
	}

	productBL := products.NewProductBL(productDL)
	productHandler := productapi.NewProductHandler(productBL)

	productRoutesGroup := router.Group("/products")
	{
		productRoutesGroup.GET("/", appcontext.APIContextMiddleware(productHandler.GetProducts))
		productRoutesGroup.GET("/:id", appcontext.APIContextMiddleware(productHandler.GetProductsByID))
		productRoutesGroup.POST("/", appcontext.APIContextMiddleware(productHandler.InsertProduct))
		productRoutesGroup.PUT("/:id", appcontext.APIContextMiddleware(productHandler.UpdateProduct))
		productRoutesGroup.DELETE("/:id", appcontext.APIContextMiddleware(productHandler.DeleteProduct))
	}
}

func registerSpaceGridRoutes(router *gin.RouterGroup, sqlDBConn *sqlx.DB) {
	var spaceGridDL spacegrids.SpaceGridDL
	if sqlDBConn == nil {
		fmt.Println("Falling back to using mock DB data for SpaceGrid Routes")
		spaceGridDL = spacegrids.NewSpaceGridDLMock()
	} else {
		spaceGridDL = spacegrids.NewSpaceGridDL(sqlDBConn)
	}

	spaceGridBL := spacegrids.NewSpaceGridBL(spaceGridDL)
	spaceGridHandler := spacegridapi.NewSpaceGridHandler(spaceGridBL)

	spaceGridRoutesGroup := router.Group("/space-grid")
	{
		spaceGridRoutesGroup.GET("/", appcontext.APIContextMiddleware(spaceGridHandler.GetSpaceRows))
		spaceGridRoutesGroup.GET("/:id", appcontext.APIContextMiddleware(spaceGridHandler.GetSpaceRowByID))
		spaceGridRoutesGroup.POST("/", appcontext.APIContextMiddleware(spaceGridHandler.InsertSpaceRow))
		spaceGridRoutesGroup.PUT("/:id", appcontext.APIContextMiddleware(spaceGridHandler.UpdateSpaceRow))
		spaceGridRoutesGroup.DELETE("/:id", appcontext.APIContextMiddleware(spaceGridHandler.DeleteSpaceRow))
	}
}
