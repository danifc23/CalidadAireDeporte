package dominio

import "time"

type Medicion struct {
	Estacion string
	Valores  map[Contaminante]DatoContaminante
}
type HistorialMediciones struct {
	Mediciones map[string]map[time.Time]Medicion
}
