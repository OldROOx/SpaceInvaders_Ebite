package main

import (
	"context"
	"log"
	"sync"

	"github.com/hajimehoshi/ebiten/v2"
)

func main() {
	var grupoEspera sync.WaitGroup
	ctx, cancelar := context.WithCancel(context.Background())

	estadoJuego := NuevoEstadoJuego()

	grupoEspera.Add(1)
	go EjecutarLogicaEnemigos(&grupoEspera, ctx, estadoJuego)

	grupoEspera.Add(1)
	go EjecutarLogicaBalas(&grupoEspera, ctx, estadoJuego)

	ebiten.SetWindowSize(AnchoPantalla, AltoPantalla)
	ebiten.SetWindowTitle("Space Invaders Concurrente en Go")

	juego := &Juego{
		Estado: estadoJuego,
	}

	if err := ebiten.RunGame(juego); err != nil {
		log.Fatal(err)
	}

	cancelar()
	grupoEspera.Wait()
	log.Println("Todas las goroutines han finalizado. Aplicación cerrada.")
}
