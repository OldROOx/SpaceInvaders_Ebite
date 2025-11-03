package main

import (
	"sync"
)

const (
	AnchoPantalla    = 640
	AltoPantalla     = 480
	VelocidadBala    = 5.0
	TamanoJugador    = 10
	TamanoEnemigoX   = 20
	TamanoEnemigoY   = 10
	VelocidadJugador = 3.0
)

type Posicion struct {
	X float64
	Y float64
}

type EstadoJuego struct {
	mu sync.Mutex

	Jugador Posicion

	Enemigos     []Posicion
	BalasJugador []Posicion

	Puntaje           int
	EnemigosRestantes int

	canalEventos chan string
}

func NuevoEstadoJuego() *EstadoJuego {
	return &EstadoJuego{
		Jugador:           Posicion{X: AnchoPantalla / 2, Y: AltoPantalla - 40},
		Enemigos:          make([]Posicion, 0),
		BalasJugador:      make([]Posicion, 0),
		canalEventos:      make(chan string, 10),
		Puntaje:           0,
		EnemigosRestantes: 0,
	}
}
