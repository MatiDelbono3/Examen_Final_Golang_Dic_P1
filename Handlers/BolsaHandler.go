package handlers

import (
	"Examen_Final_Golang_Dic_P1/dto"
	"Examen_Final_Golang_Dic_P1/service"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type BolsaHandler struct {
	bolsaService service.BolsaService
}

func NewBolsaHandler(bolsaService service.BolsaInterface) *BolsaHandler {
	return &BolsaHandler{bolsaService: service.BolsaService{}}
}

func (handler *BolsaHandler) CalcularPromedioCierre(c *gin.Context) {
	var promedio dto.Promedio

	err := c.ShouldBindJSON(&promedio)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})

	} else {
		err, resultado := handler.bolsaService.CalcularPromedioCierre(&promedio)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		} else {
			c.JSON(http.StatusOK, gin.H{"resultado": resultado})
		}

	}

}

func (handler *BolsaHandler) CalcularVolatilidad(c *gin.Context) {
	var volatilidad dto.Volatilidad
	err := c.ShouldBindJSON(&volatilidad)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})

	} else {
		resultado, err := handler.bolsaService.CalcularVolatilidad(volatilidad)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		} else {
			c.JSON(http.StatusOK, gin.H{"respuesta": resultado})
		}

	}

}

func (handler *BolsaHandler) ObtenerTablaProyeccion(c *gin.Context) {
	PrecioInicialStr := c.Query("PrecioInicial")
	TasaCrecimientoStr := c.Query("tasaCrecimiento")
	aniosStr := c.Query("anios")

	PrecioInicial, err := strconv.ParseFloat(PrecioInicialStr, 64)
	tasaCrecimiento, err := strconv.ParseFloat(TasaCrecimientoStr, 64)
	anios, err := strconv.Atoi(aniosStr)

	var proyeccionResponse = dto.ProyeccionResponse{
		PrecioInicial:   PrecioInicial,
		TasaCrecimiento: tasaCrecimiento,
		Anios:           anios,
	}

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})

	} else {
		resultado, err := handler.bolsaService.ObtenerTablaProyeccion(proyeccionResponse)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		} else {
			c.JSON(http.StatusOK, gin.H{"respuesta": resultado})
		}

	}

}
