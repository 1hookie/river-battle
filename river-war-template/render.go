package main

import (
	"river-war-client/internal/api"

	"fmt"
)

func renderBoards(state api.StateResponse) {
	size := len(state.EnemyView)

	fmt.Print("           ")
	for i := 0; i < size; i++ {
		if i%10 == 0 {
			fmt.Print(i / 10)
		} else {
			fmt.Print(" ")
		}
	}
	fmt.Println()

	fmt.Print("           ")
	for i := 0; i < size; i++ {
		fmt.Print(i % 10)
	}

	fmt.Println()

	fmt.Printf("своё поле |%s|\n", state.OwnBoard)
	fmt.Printf("враг      |%s|\n", state.EnemyView)

	fmt.Println("* — целый корабль")
	fmt.Println("x — попадание")
	fmt.Println("o — промах")
	fmt.Println("? — неизвестная клетка")
	fmt.Println("пробел — пустая клетка")
}
