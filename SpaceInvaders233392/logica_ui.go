package main

import (
	"fmt"
	"image/color"
	"log"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

type Juego struct {
	Estado *EstadoJuego
}

func (j *Juego) Layout(anchoExterior, altoExterior int) (int, int) {
	return AnchoPantalla, AltoPantalla
}

func (j *Juego) Update() error {
	j.Estado.mu.Lock()

	if ebiten.IsKeyPressed(ebiten.KeyLeft) {
		j.Estado.Jugador.X -= VelocidadJugador
	}
	if ebiten.IsKeyPressed(ebiten.KeyRight) {
		j.Estado.Jugador.X += VelocidadJugador
	}
	if j.Estado.Jugador.X < 0 {
		j.Estado.Jugador.X = 0
	}
	if j.Estado.Jugador.X > AnchoPantalla-TamanoJugador {
		j.Estado.Jugador.X = AnchoPantalla - TamanoJugador
	}

	if inpututil.IsKeyJustPressed(ebiten.KeySpace) {
		j.Estado.BalasJugador = append(j.Estado.BalasJugador, Posicion{X: j.Estado.Jugador.X + TamanoJugador/2 - 1, Y: j.Estado.Jugador.Y})
	}
	j.Estado.mu.Unlock()

	select {
	case evento := <-j.Estado.canalEventos:
		log.Println("EVENTO Concurrente:", evento)
	default:
	}
	return nil
}

func (j *Juego) Draw(pantalla *ebiten.Image) {
	pantalla.Fill(color.RGBA{R: 0x00, G: 0x00, B: 0x20, A: 0xff}) // Fondo

	j.Estado.mu.Lock()

	ebitenutil.DrawRect(pantalla, j.Estado.Jugador.X, j.Estado.Jugador.Y, TamanoJugador, TamanoJugador, color.White)

	for _, e := range j.Estado.Enemigos {
		ebitenutil.DrawRect(pantalla, e.X, e.Y, TamanoEnemigoX, TamanoEnemigoY, color.RGBA{R: 255, G: 0, B: 0, A: 255})
	}

	for _, b := range j.Estado.BalasJugador {
		ebitenutil.DrawRect(pantalla, b.X, b.Y, 2, 8, color.RGBA{R: 0, G: 255, B: 255, A: 255})
	}

	puntaje := j.Estado.Puntaje
	restantes := j.Estado.EnemigosRestantes

	j.Estado.mu.Unlock() // Desbloquear

	ebitenutil.DebugPrintAt(pantalla, fmt.Sprintf(
		"Puntaje: %d | Enemigos Restantes: %d\nTPS: %0.2f",
		puntaje, restantes, ebiten.ActualTPS()), 10, 10)
}
