package dominio

import (
	"testing"
	"time"
)

func TestBuscarMedicion(t *testing.T) {
	fecha := time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)

	historial := HistorialMediciones{
		Mediciones: map[string]map[time.Time]Medicion{
			"Granada": {
				fecha: Medicion{Estacion: "Granada"},
			},
		},
	}

	medicion, existe := historial.BuscarMedicion("Granada", fecha)

	if !existe || medicion.Estacion != "Granada" {
		t.Error("No se ha encontrado la medicion")
	}

	_, existe = historial.BuscarMedicion("Almeria", fecha)

	if existe {
		t.Error("La medicion no deberia existir")
	}
}
