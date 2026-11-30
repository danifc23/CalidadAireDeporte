package dominio

import "time"

type Prediccion struct {
	Estacion       string
	FechaHora      time.Time
	Valores        map[Contaminante]DatoContaminante
	DeportePosible bool
}
