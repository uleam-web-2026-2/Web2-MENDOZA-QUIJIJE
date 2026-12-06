package cobros

import (
	"context"
	"errors"
	"testing"
)

// almacenFalso imita la tabla cobros: el mapa por clave es la PRIMARY KEY.
type almacenFalso struct {
	cobros  map[string]Cobro
	cupones map[string]int
	usados  map[string]bool // cupón|jugador ya aprobado con otra clave
}

func (a *almacenFalso) Registrar(_ context.Context, c Cobro) (Cobro, bool, error) {
	if hay, ok := a.cobros[c.Clave]; ok {
		return hay, false, nil
	}
	a.cobros[c.Clave] = c
	return c, true, nil
}
func (a *almacenFalso) Terminar(_ context.Context, clave, estado, motivo string) error {
	c := a.cobros[clave]
	c.Estado, c.Motivo, c.Reciente = estado, motivo, false
	a.cobros[clave] = c
	return nil
}
func (a *almacenFalso) Cupon(_ context.Context, codigo string) (int, error) {
	return a.cupones[codigo], nil
}
func (a *almacenFalso) CuponUsado(_ context.Context, codigo string, _ uint, _ string) (bool, error) {
	return a.usados[codigo], nil
}

// pasarelaQueCuenta cuenta cuántas veces se cobró de verdad.
type pasarelaQueCuenta struct{ veces int }

func (p *pasarelaQueCuenta) Cobrar(ctx context.Context, clave, tarjeta string, monto int) (bool, string, error) {
	p.veces++
	return PasarelaDePrueba{}.Cobrar(ctx, clave, tarjeta, monto)
}

type salidaFalsa struct{ publicados []Resultado }

func (s *salidaFalsa) Publicar(_ context.Context, r Resultado) error {
	s.publicados = append(s.publicados, r)
	return nil
}

func preparar() (*Servicio, *almacenFalso, *pasarelaQueCuenta, *salidaFalsa) {
	alm := &almacenFalso{cobros: map[string]Cobro{}, cupones: map[string]int{"BIENVENIDA10": 10}, usados: map[string]bool{}}
	pas := &pasarelaQueCuenta{}
	sal := &salidaFalsa{}
	return Nuevo(alm, pas, sal), alm, pas, sal
}

// La prueba que nombra la hoja (parte 4) y busca la rúbrica (2.2): el mismo
// cobro_pedido llega dos veces, como pasa en toda cola, y se cobra una vez.
// La segunda vez se repite la misma respuesta, por si la primera se perdió.
func TestMismoPagoDosVecesSeCobraUnaVez(t *testing.T) {
	srv, alm, pasarela, salida := preparar()
	pedido := Pedido{Clave: "clave-42", InscripcionID: 42, JugadorID: 1, Monto: 250, Tarjeta: "4242 4242 4242 4242"}
	for range 2 { // el mismo mensaje llega dos veces
		if err := srv.Procesar(context.Background(), pedido); err != nil {
			t.Fatal(err)
		}
	}
	if pasarela.veces != 1 {
		t.Fatalf("se cobró %d veces; tenía que ser una", pasarela.veces)
	}
	if len(alm.cobros) != 1 || alm.cobros["clave-42"].Estado != Aprobado {
		t.Fatalf("tenía que quedar un solo cobro aprobado: %+v", alm.cobros)
	}
	if len(salida.publicados) != 2 || salida.publicados[0] != salida.publicados[1] {
		t.Fatalf("las dos respuestas tenían que ser iguales: %+v", salida.publicados)
	}
	if r := salida.publicados[0]; r.Estado != Aprobado || r.MontoCobrado != 250 || r.InscripcionID != 42 {
		t.Fatalf("respuesta inesperada: %+v", r)
	}
}

// Con BIENVENIDA10, 2,50 pasa a 2,25 antes de cobrar.
func TestElCuponDescuentaAntesDeCobrar(t *testing.T) {
	srv, _, pasarela, salida := preparar()
	if err := srv.Procesar(context.Background(), Pedido{Clave: "c1", InscripcionID: 7, JugadorID: 1, Monto: 250, Cupon: "bienvenida10", Tarjeta: TarjetaAprobada}); err != nil {
		t.Fatal(err)
	}
	r := salida.publicados[0]
	if pasarela.veces != 1 || r.Estado != Aprobado || r.Monto != 250 || r.MontoCobrado != 225 || r.Cupon != "BIENVENIDA10" {
		t.Fatalf("el cupón tenía que bajar 250 a 225: %+v", r)
	}
}

// La tarjeta 4000…0002 se rechaza y no hay monto cobrado; un cupón que no
// existe, o que el jugador ya usó, se rechaza sin pasar por la pasarela.
func TestRechazos(t *testing.T) {
	for _, caso := range []struct {
		nombre, tarjeta, cupon, motivo string
		usado                          bool
		cobros                         int
	}{
		{"tarjeta rechazada", TarjetaRechazada, "", "la tarjeta fue rechazada", false, 1},
		{"otra tarjeta", "5555 5555 5555 4444", "", "esa no es una tarjeta de prueba", false, 1},
		{"cupón que no existe", TarjetaAprobada, "GRATIS", "el cupón GRATIS no existe o ya no está activo", false, 0},
		{"cupón ya usado", TarjetaAprobada, "BIENVENIDA10", "ya usaste el cupón BIENVENIDA10 en otro pago", true, 0},
	} {
		t.Run(caso.nombre, func(t *testing.T) {
			srv, alm, pasarela, salida := preparar()
			alm.usados["BIENVENIDA10"] = caso.usado
			if err := srv.Procesar(context.Background(), Pedido{Clave: "c", InscripcionID: 7, JugadorID: 1, Monto: 250, Cupon: caso.cupon, Tarjeta: caso.tarjeta}); err != nil {
				t.Fatal(err)
			}
			r := salida.publicados[0]
			if r.Estado != Rechazado || r.Motivo != caso.motivo || r.MontoCobrado != 0 || pasarela.veces != caso.cobros {
				t.Fatalf("esperaba rechazo «%s» con %d cobros: %+v (cobró %d)", caso.motivo, caso.cobros, r, pasarela.veces)
			}
			if c := alm.cobros["c"]; c.Estado != Rechazado || c.TarjetaFinal == "" || len(c.TarjetaFinal) != 4 {
				t.Fatalf("el cobro tenía que quedar rechazado y con solo 4 dígitos: %+v", c)
			}
		})
	}
}

// Si otra copia de pagos está cobrando la misma clave (procesando hace
// menos de un minuto), no se cobra: el mensaje vuelve a la cola. Si lleva
// más, el programa se cayó a medias y este lo termina.
func TestEnCursoVuelveALaColaYElAbandonadoSeTermina(t *testing.T) {
	srv, alm, pasarela, salida := preparar()
	alm.cobros["c"] = Cobro{Clave: "c", InscripcionID: 7, Monto: 250, MontoCobrado: 250, Estado: Procesando, Reciente: true}
	pedido := Pedido{Clave: "c", InscripcionID: 7, JugadorID: 1, Monto: 250, Tarjeta: TarjetaAprobada}
	if err := srv.Procesar(context.Background(), pedido); !errors.Is(err, ErrEnCurso) {
		t.Fatalf("esperaba ErrEnCurso, llegó %v", err)
	}
	if pasarela.veces != 0 || len(salida.publicados) != 0 {
		t.Fatal("no tenía que cobrar ni publicar mientras otra copia cobra")
	}
	c := alm.cobros["c"]
	c.Reciente = false
	alm.cobros["c"] = c
	if err := srv.Procesar(context.Background(), pedido); err != nil {
		t.Fatal(err)
	}
	if pasarela.veces != 1 || salida.publicados[0].Estado != Aprobado {
		t.Fatalf("el cobro abandonado tenía que terminarse: %+v", salida.publicados)
	}
}

func TestPedidoInvalidoSeDescarta(t *testing.T) {
	srv, _, pasarela, _ := preparar()
	if err := srv.Procesar(context.Background(), Pedido{InscripcionID: 7, Monto: 250}); !errors.Is(err, ErrPedidoInvalido) {
		t.Fatalf("sin clave tenía que ser ErrPedidoInvalido: %v", err)
	}
	if pasarela.veces != 0 {
		t.Fatal("no tenía que cobrar")
	}
}
