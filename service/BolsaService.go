package service

import (
	"Examen_Final_Golang_Dic_P1/dto"
	"errors"
)

type BolsaInterface interface {
	CalcularPromedioCierre(*dto.Promedio) (error, float64)
	CalcularVolatilidad(dto.Volatilidad) (float64, error)
	ObtenerTablaProyeccion(dto.ProyeccionResponse) ([]dto.ProyeccionResponse, error)
}
type BolsaService struct{}

func NewBolsaService() *BolsaService {
	return &BolsaService{}
}

func (f *BolsaService) CalcularPromedioCierre(promedio *dto.Promedio) (error, float64) {
	if len(promedio.PreciosCierre) == 0 {
		return errors.New("la lista de precios de cierre está vacía"), 0
	}

	totalPrecios := 0.0
	SumaPrecios := 0.0
	for _, precio := range promedio.PreciosCierre {
		if precio > 0 {
			totalPrecios++
			SumaPrecios += float64(precio)
		}
	}
	return nil, SumaPrecios / totalPrecios

}

func (f *BolsaService) CalcularVolatilidad(volatilidad dto.Volatilidad) (float64, error) {

	if len(volatilidad.PreciosCierre) < 2 {
		return 0, errors.New("Para calcular esta métrica, la lista debe tener más de 2 valores")
	}

	var suma float64

	for _, v := range volatilidad.PreciosCierre {
		suma += v
	}

	media := suma / float64(len(volatilidad.PreciosCierre))
	var suma2 float64

	for _, v := range volatilidad.PreciosCierre {
		d := v - media
		suma += d * d
	}

	return suma2 / float64(len(volatilidad.PreciosCierre)-1), nil
}

func (f *BolsaService) ObtenerTablaProyeccion(ProyeccionResponse dto.ProyeccionResponse) ([]dto.ProyeccionResponse, error) {
	if ProyeccionResponse.PrecioInicial <= 0 || ProyeccionResponse.TasaCrecimiento <= 0 || ProyeccionResponse.TasaCrecimiento > 100 || ProyeccionResponse.Anios <= 0 {
		return nil, errors.New("capital inicial, tasa de interés y años deben ser mayores a cero")
	}
	var tabla []dto.ProyeccionResponse
	inicio := ProyeccionResponse.PrecioInicial
	for i := 1; i <= ProyeccionResponse.Anios; i++ {
		crecimiento := inicio * (ProyeccionResponse.PrecioInicial / 100)
		precioFinal := inicio + crecimiento
		tabla = append(tabla, dto.ProyeccionResponse{
			Anios:           i,
			TasaCrecimiento: crecimiento,
			PrecioInicial:   precioFinal,
		})
		inicio = precioFinal
	}

	return tabla, nil
}
