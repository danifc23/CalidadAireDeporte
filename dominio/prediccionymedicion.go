package dominio

import "time"

type Medicion struct {
	FechaHora time.Time
	Valores   map[Contaminante]DatoContaminante
}
type Historial struct {
	Mediciones []Medicion
}

type Prediccion struct {
	Estacion       string
	FechaHora      time.Time
	Valores        map[Contaminante]DatoContaminante
	DeportePosible bool
}
