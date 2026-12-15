package dominio

import "time"

type Medicion struct {
	Estacion string
	Valores  map[Contaminante]DatoContaminante
}
type HistorialMediciones struct {
	Mediciones map[string]map[time.Time]Medicion
}

func (h HistorialMediciones) BuscarMedicion(estacion string, fecha time.Time) (Medicion, bool) {
	medicion, existe := h.Mediciones[estacion][fecha]
	return medicion, existe
}
