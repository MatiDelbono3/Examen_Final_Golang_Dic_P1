package main

import (
	handlers "Examen_Final_Golang_Dic_P1/Handlers"
	service "Examen_Final_Golang_Dic_P1/service"

	"github.com/gin-gonic/gin"
)

var (
	router *gin.Engine

	bolsaHandler *handlers.BolsaHandler
)

func main() {

	router = gin.Default()

	dependencies()

	mappingRoutes()

	router.Run(":8080")
}

func mappingRoutes() {
	// authClient := &clients.AuthClient{}
	// authMiddleware := middlewares.NewAuthMiddleware(authClient)

	// router.Use(middlewares.CORSMiddleware())
	// router.Use(authMiddleware.ValidateToken)

	groupFinanzas := router.Group("/bolsa")
	// groupFinanzas.Use(authMiddleware.ValidateToken)
	groupFinanzas.GET("/", bolsaHandler.ObtenerTablaProyeccion)
	groupFinanzas.POST("/preciosCierre", bolsaHandler.CalcularVolatilidad)
	groupFinanzas.POST("/", bolsaHandler.CalcularPromedioCierre)

}

func dependencies() {

	bolsaService := service.NewBolsaService()

	// Pasa esta instancia al handler
	bolsaHandler = handlers.NewBolsaHandler(bolsaService)

}
