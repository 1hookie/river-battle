package main

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"os"
	"slices"
	"strconv"
	"strings"
)

func normalize(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

// parsePlacement разбирает и проверяет расстановку по правилам сервера (§4.6):
// токены длина:позиция в любом порядке, состав кораблей равен ships, корабли не
// пересекаются и не касаются (зазор ≥ 1 клетка). Возвращает нормализованную
// строку для отправки — её можно слать на сервер как есть.
func parsePlacement(input string, fieldSize int, ships []int) (string, error) {
	tokens := strings.Fields(input)
	if len(tokens) != len(ships) {
		return "", fmt.Errorf("число кораблей: нужно %d, получено %d", len(ships), len(tokens))
	}

	board := bytes.Repeat([]byte{'.'}, fieldSize) // '.' — клетка свободна, '*' — занята
	left := slices.Clone(ships)                   // состав кораблей, израсходованный по мере разбора

	for _, tok := range tokens {
		lengthText, posText, ok := strings.Cut(tok, ":")
		if !ok {
			return "", fmt.Errorf("токен %q: ожидается формат длина:позиция", tok)
		}

		length, err := strconv.Atoi(lengthText)
		if err != nil || length <= 0 {
			return "", fmt.Errorf("токен %q: длина — целое число больше нуля", tok)
		}

		pos, err := strconv.Atoi(posText)
		if err != nil || pos < 0 || pos+length > fieldSize {
			return "", fmt.Errorf("токен %q: позиция вне поля 0..%d", tok, fieldSize-length)
		}

		index := slices.Index(left, length)
		if index < 0 {
			return "", fmt.Errorf("токен %q: корабля длиной %s в расстановке нет, нужно %v", tok, lengthText, ships)
		}
		left = slices.Delete(left, index, index+1)

		// Зазор ≥ 1: проверяем клетку слева и справа от корабля, она должна быть свободна.
		for i := max(0, pos-1); i <= min(fieldSize-1, pos+length); i++ {
			if board[i] != '.' {
				return "", fmt.Errorf("токен %q: корабль пересекается с другим или нарушает зазор ≥ 1", tok)
			}
		}
		for i := pos; i < pos+length; i++ {
			board[i] = '*'
		}
	}

	return strings.Join(tokens, " "), nil
}

// stdin один на процесс: новый Scanner на каждый вызов теряет недочитанный буфер stdin.
var stdin = bufio.NewScanner(os.Stdin)

func getText(ask string) (string, error) {
	fmt.Println(ask)
	if !stdin.Scan() {
		if err := stdin.Err(); err != nil {
			return "", err
		}
		return "", io.EOF // stdin закрыт: вызывающий должен выйти, а не крутиться
	}

	return normalize(stdin.Text()), nil
}
