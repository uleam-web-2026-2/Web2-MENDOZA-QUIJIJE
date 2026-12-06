package negocio

// Aviso es lo que se le cuenta a una persona cuando cambia algo suyo.
// Sale como JSON por el WebSocket: el hito 3 pide al menos tipo e id.
// En EventoSports el registro es la inscripción: ID es el de la inscripción.
type Aviso struct {
	Tipo     string `json:"tipo"`
	ID       uint   `json:"id"`
	Estado   string `json:"estado"`
	EventoID uint   `json:"evento_id,omitempty"` // reto: a qué evento se inscribieron
	// Hito 3 · pagos: por qué se rechazó un pago con tarjeta, o por qué se
	// cobró sin confirmar (sin cupos).
	Motivo string `json:"motivo,omitempty"`
}

// Avisador es lo que el servicio necesita para avisar. El servicio no
// sabe si el aviso sale por WebSocket, por SSE o por correo: solo dice
// a quién y qué.
//
// «A quién» es el id del usuario (el mismo número que el subject del
// token y que inscripciones.jugador_id), no su nombre: así el dueño que
// guardó la inscripción y la llave con la que se busca en el mapa de
// avisos son el mismo dato, y el compilador no deja mezclarlos.
//
// Hito 3: la inscripción nueva también va con Enviar, al organizador del
// evento. En el taller 13 iba con AvisarAlNegocio a todos los organizadores
// conectados, y así un organizador se enteraba de los eventos de otro.
type Avisador interface {
	Enviar(usuarioID uint, av Aviso)
}
