package main

import "testing"

func TestParsePlacement(t *testing.T) {
	ships := []int{3, 2, 1}

	t.Run("валидные", func(t *testing.T) {
		for _, in := range []string{
			"3:8 2:15 1:2",    // пример из спеки
			"1:2 2:15 3:8",    // любой порядок
			"3:0 2:4 1:7",     // зазор ровно 1 клетка
			"3:8  2:15   1:2", // лишие пробелы
		} {
			got, err := parsePlacement(in, 20, ships)
			if err != nil {
				t.Errorf("%q: unexpected error: %v", in, err)
				continue
			}
			if want := normalize(in); got != want {
				t.Errorf("%q: got %q, want %q", in, got, want)
			}
		}
	})

	t.Run("невалидные", func(t *testing.T) {
		for _, in := range []string{
			"",                     // пусто
			"3:8 2:15",             // мало кораблей
			"3:8 2:15 1:2 1:19",    // много кораблей
			"3:8 2:15 3:2",         // состав не совпадает: нет двойки
			"4:8 2:15 1:2",         // длины нет в ships
			"3-8 2:15 1:2",         // нет двоеточия
			"3: 2:15 1:2",          // пустая позиция
			"0:8 2:15 1:2",         // нулевая длина
			"-1:8 2:15 1:2",        // отрицательная длина
			"3:18 2:2 1:0",         // за границы поля
			"3:-1 2:15 1:2",        // позиция меньше нуля
			"3:8 3:12 1:2",         // пересечение
			"2:0 2:2 1:19",         // корабли касаются, зазора нет
			"  *     ***    **   ", // строка из звёздочек — сервер отвечает 400
		} {
			if got, err := parsePlacement(in, 20, ships); err == nil {
				t.Errorf("%q: want error, got %q", in, got)
			}
		}
	})
}
