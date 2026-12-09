// Todos los textos de carga, sin datos y error de cada pantalla, en un solo
// lugar: así se copian tal cual a la hoja del hito (parte 2).
// Regla de datos creíbles: ninguna de las palabras de la lista del curso.
// La única excepción es el título «Pago de prueba», que la rúbrica exige.

export const textos = {
  general: {
    sinConexion: 'No pudimos conectarnos. Revisa tu internet e inténtalo de nuevo.',
    errorDesconocido: 'Algo salió mal de nuestro lado. Inténtalo de nuevo en un momento.',
    reintentar: 'Reintentar',
    despertando: 'Estamos despertando el servidor… la primera vez puede tardar un minuto.',
    sesionVencida: 'Tu sesión terminó, vuelve a entrar.',
    soloJugador: 'Esta pantalla es para jugadores. Entra con una cuenta de jugador.',
    soloOrganizador: 'Esta pantalla es para organizadores. Entra con una cuenta de organizador.',
    noEncontrada: 'Esta página no existe. Vuelve a los eventos.',
  },

  eventos: {
    cargando: 'Estamos trayendo los eventos… la primera vez puede tardar un minuto.',
    vacio: 'Todavía no hay eventos publicados. Vuelve pronto.',
    vacioConFiltros: 'No hay eventos con esos filtros. Quita alguno para ver más.',
    error: 'No pudimos cargar los eventos. Revisa tu conexión e inténtalo de nuevo.',
  },

  ia: {
    titulo: 'Busca como lo dirías',
    ejemplo: 'fútbol casual el sábado en Manta',
    sinSesion: 'Inicia sesión para buscar con IA.',
    cargando: 'Leyendo tu búsqueda…',
    noEntendio: 'No entendimos tu búsqueda. Escríbela de otra forma (por ejemplo «pádel el viernes en Portoviejo») o usa los filtros.',
    limite: 'Usaste la búsqueda con IA muchas veces en esta hora. Usa los filtros mientras tanto.',
    caida: 'El asistente no responde ahora. Usa los filtros, funcionan igual.',
    error: 'No pudimos leer tu búsqueda. Usa los filtros, funcionan igual.',
    entendimos: 'Entendimos:',
    vacia: 'Escribe qué quieres jugar, cuándo y dónde.',
  },

  evento: {
    cargando: 'Estamos trayendo el evento…',
    vacio: 'Este evento ya no existe. Mira los otros eventos.',
    error: 'No pudimos cargar el evento. Revisa tu conexión e inténtalo de nuevo.',
    sinCupos: 'Ya no quedan cupos en este evento.',
    empezado: 'Este evento ya empezó.',
    inscribiendo: 'Guardando tu cupo…',
    inscrito: 'Listo. Tu cupo quedó reservado.',
    siguientePaso: 'Paga con DeUna, en efectivo, con tarjeta o registra tu transferencia para asegurar el cupo.',
    siguientePasoGratis: 'Es gratis: confirma tu inscripción para asegurar el cupo.',
    entrarParaInscribirte: 'Inicia sesión para inscribirte',
  },

  entrar: {
    cargando: 'Entrando…',
    vacio: 'Escribe tu usuario y tu contraseña para entrar.',
    error: 'Usuario o contraseña incorrectos.',
    muchosIntentos: 'Espera un minuto antes de volver a intentar.',
  },

  registro: {
    cargando: 'Creando tu cuenta…',
    vacio: 'Completa los datos marcados para crear tu cuenta.',
    error: 'No pudimos crear tu cuenta. Inténtalo de nuevo en un momento.',
    yaExiste: 'Ese usuario o ese correo ya tienen una cuenta. Inicia sesión o usa otros.',
    muchas: 'Se crearon muchas cuentas desde tu red. Espera un rato e inténtalo de nuevo.',
    usuario: 'El usuario lleva de 3 a 30 letras minúsculas, números, punto o guion, sin espacios.',
    correo: 'Escribe un correo válido, como nombre@correo.com.',
    clave: 'La contraseña necesita al menos 8 caracteres.',
  },

  misInscripciones: {
    cargando: 'Estamos trayendo tus inscripciones…',
    vacio: 'Todavía no tienes inscripciones. Explora los eventos.',
    error: 'No pudimos cargar tus inscripciones. Revisa tu conexión e inténtalo de nuevo.',
  },

  inscripcion: {
    cargando: 'Estamos trayendo tu inscripción…',
    vacio: 'No encontramos esta inscripción. Mira tus inscripciones.',
    error: 'No pudimos cargar la inscripción. Revisa tu conexión e inténtalo de nuevo.',
  },

  pago: {
    cargando: 'Preparando tu pago…',
    vacio: 'Esta inscripción no tiene nada por pagar.',
    error: 'No pudimos preparar el pago. Revisa tu conexión e inténtalo de nuevo.',
    titulo: 'Pago de prueba',
    aviso: 'No se cobra dinero real. Usa una de las tarjetas de demostración.',
    tarjetas: 'Tarjetas de demostración: 4242 4242 4242 4242 sale aprobada y 4000 0000 0000 0002 sale rechazada.',
    enviando: 'Enviando tu pago…',
    pendiente: 'Pago pendiente',
    pendienteDetalle: 'Tu pago está en cola; te avisamos apenas se procese. Puede tardar hasta un minuto.',
    aprobado: 'Pago aprobado. Tu inscripción quedó «Confirmada».',
    revisarAhora: 'Revisar si ya se confirmó',
    rechazado: 'El pago no pasó',
    reintentar: 'Puedes intentar de nuevo.',
    cuponBien: 'Cupón aplicado: 10 % menos.',
    cuponMal: 'Ese cupón no existe.',
    tarjetaMal: 'Usa una de las dos tarjetas de demostración.',
    usarDemo: 'Llenar con la tarjeta que sale aprobada',
    pasos: 'Pasos: 1) llena la tarjeta con el botón, 2) aplica el cupón si tienes uno, 3) toca «Pagar».',
  },

  transferencia: {
    enviando: 'Enviando tu transferencia…',
    revisando: 'Tu transferencia está en revisión. Te avisamos cuando el organizador la apruebe.',
    faltan: 'Escribe el banco y el número de referencia de la transferencia.',
  },

  misEventos: {
    cargando: 'Estamos trayendo tus eventos…',
    vacio: 'Todavía no tienes eventos. Crea el primero.',
    error: 'No pudimos cargar tus eventos. Revisa tu conexión e inténtalo de nuevo.',
  },

  crearEvento: {
    cargando: 'Estamos trayendo las sedes…',
    vacio: 'Todavía no hay sedes para elegir. Escríbenos para agregar la tuya.',
    error: 'No pudimos cargar las sedes. Revisa tu conexión e inténtalo de nuevo.',
    enviando: 'Publicando tu evento…',
    creado: 'Tu evento está publicado.',
    titulo: 'Escribe un título para el evento.',
    fecha: 'La fecha tiene que ser futura.',
    cupos: 'Al menos 1 cupo.',
    precio: 'El precio no puede ser negativo.',
    sede: 'Elige una sede.',
  },

  inscritos: {
    cargando: 'Estamos trayendo los inscritos…',
    vacio: 'Todavía nadie se inscribe en este evento. Comparte el enlace.',
    error: 'No pudimos cargar los inscritos. Revisa tu conexión e inténtalo de nuevo.',
  },

  reportes: {
    cargando: 'Estamos armando tus reportes…',
    vacio: 'Todavía no hay inscripciones en tus eventos. Cuando lleguen, aquí verás los números.',
    error: 'No pudimos cargar los reportes. Revisa tu conexión e inténtalo de nuevo.',
  },

  avisos: {
    inscripcionNueva: 'Nueva inscripción en tu evento.',
    estadoCambiado: (estado) => `Tu inscripción pasó a «${estado}».`,
    pagoAprobado: 'Pago aprobado. Tu inscripción quedó «Confirmada».',
    pagoAprobadoOrganizador: 'Llegó un pago en tu evento.',
    pagoRechazado: (motivo) => `El pago no pasó${motivo ? `: ${motivo}` : ''}. Puedes intentar de nuevo.`,
  },
}
