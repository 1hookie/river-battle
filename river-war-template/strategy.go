package main

import (
	"river-war-client/internal/api"

	"context"
	"errors"
	"fmt"
	"strconv"
)

// Strategy — кто отвечает за действия игрока (§4.1). Реализация спрашивает
// человека через терминал; цикл (§4.4) про неё ничего не знает.
type Strategy interface {
	// Placement возвращает числовую расстановку вида «3:8 2:15 1:2».
	Placement(ctx context.Context, state api.StateResponse) (string, error)
	// Shot возвращает позицию выстрела 0..fieldSize-1.
	Shot(ctx context.Context, state api.StateResponse) (int, error)
}

type HumanStrategy struct{}

var ErrQuit = errors.New("quit from game")

func (h *HumanStrategy) Placement(ctx context.Context, state api.StateResponse) (string, error) {
	fmt.Println("Размер поля:", state.FieldSize)
	fmt.Println("Доступные корабли:", state.Ships)

	for {
		input, err := getText("Введите расстановку кораблей:")
		if err != nil {
			return "", err
		}

		switch input {
		case "help":
			fmt.Println(`
			Формат ввода: длина:позиция
			Пример расстановки: 3:8 2:15 1:2

	           		   0         1
	           		   01234567890123456789
			своё поле |  *     ***    **   |

			* — корабль
			Между кораблями должна быть минимум одна пустая клетка.`)
			continue

		case "quit", "exit":
			return "", ErrQuit
		}

		ans, err := parsePlacement(input, state.FieldSize, state.Ships)
		if err != nil {
			fmt.Println("ошибка: ", err)
			continue
		}
		return ans, nil

	}
}

func (h *HumanStrategy) Shot(ctx context.Context, state api.StateResponse) (int, error) {
	for {
		input, err := getText("Введите позицию выстрела:")
		if err != nil {
			return 0, err
		}

		switch input {
		case "help":
			fmt.Printf("Введите номер клетки от 0 до %d\n", len(state.EnemyView)-1)
			fmt.Println("? — неизвестная клетка")
			fmt.Println("x — попадание")
			fmt.Println("o — промах")
			continue

		case "quit", "exit":
			return 0, ErrQuit
		}

		pos, err := strconv.Atoi(input)
		if err != nil {
			fmt.Println("Ошибка: введите целое число")
			continue
		}

		if pos < 0 || pos >= len(state.EnemyView) {
			fmt.Println("Ошибка: позиция вне поля")
			continue
		}

		if state.EnemyView[pos] != api.BoardUnknown {
			fmt.Println("Ошибка: вы уже стреляли в эту клетку")
			continue
		}

		return pos, nil
	}
}
