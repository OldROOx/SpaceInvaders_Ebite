package main

import (
	"context"
	"fmt"
	"log"
	"sync"
	"time"
)

func EjecutarLogicaEnemigos(wg *sync.WaitGroup, ctx context.Context, estado *EstadoJuego) {
	defer wg.Done()

	estado.mu.Lock()
	for y := 0; y < 3; y++ {
		for x := 0; x < 10; x++ {
			estado.Enemigos = append(estado.Enemigos, Posicion{X: 50 + float64(x*50), Y: 50 + float64(y*30)})
		}
	}
	estado.EnemigosRestantes = len(estado.Enemigos)
	estado.mu.Unlock()

	ticker := time.NewTicker(time.Millisecond * 500)
	defer ticker.Stop()

	direccion := 5.0

	for {
		select {
		case <-ctx.Done():
			log.Println("Lógica de Enemigos finalizada.")
			return
		case <-ticker.C:
			estado.mu.Lock()

			for i := range estado.Enemigos {
				estado.Enemigos[i].X += direccion
			}

			if len(estado.Enemigos) > 0 &&
				(estado.Enemigos[len(estado.Enemigos)-1].X > AnchoPantalla-TamanoEnemigoX-10 || estado.Enemigos[0].X < 10) {
				direccion *= -1
			}

			estado.mu.Unlock()
		}
	}
}

func EjecutarLogicaBalas(wg *sync.WaitGroup, ctx context.Context, estado *EstadoJuego) {
	defer wg.Done()

	ticker := time.NewTicker(time.Millisecond * 16)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			log.Println("Lógica de Balas finalizada.")
			return
		case <-ticker.C:

			estado.mu.Lock()

			balasVivas := make([]Posicion, 0, len(estado.BalasJugador))
			for _, bala := range estado.BalasJugador {
				bala.Y -= VelocidadBala
				if bala.Y > 0 {
					balasVivas = append(balasVivas, bala)
				}
			}
			estado.BalasJugador = balasVivas

			enemigosVivos := make([]Posicion, 0, len(estado.Enemigos))
			balasImpactadas := make(map[int]bool)

			for _, e := range estado.Enemigos {
				impactado := false
				for j, b := range estado.BalasJugador {
					if b.X >= e.X && b.X <= e.X+TamanoEnemigoX && b.Y >= e.Y && b.Y <= e.Y+TamanoEnemigoY {
						impactado = true
						balasImpactadas[j] = true
						break
					}
				}

				if !impactado {
					enemigosVivos = append(enemigosVivos, e)
				} else {

					estado.Puntaje += 100
					estado.canalEventos <- fmt.Sprintf("Enemigo destruido!")
				}
			}

			balasFinales := make([]Posicion, 0, len(estado.BalasJugador))
			for j, b := range estado.BalasJugador {
				if !balasImpactadas[j] {
					balasFinales = append(balasFinales, b)
				}
			}

			estado.Enemigos = enemigosVivos
			estado.BalasJugador = balasFinales
			estado.EnemigosRestantes = len(estado.Enemigos)

			estado.mu.Unlock()
		}
	}
}
