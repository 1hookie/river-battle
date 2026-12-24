package main

import (
	"river-war-client/internal/api"

	"bufio"
	"context"
	"strings"
	"testing"
)

func TestShotValid(t *testing.T) {
	oldStdin := stdin
	defer func() {
		stdin = oldStdin
	}()

	stdin = bufio.NewScanner(strings.NewReader("5\n"))

	strategy := HumanStrategy{}

	state := api.StateResponse{
		EnemyView: "????????????????????",
	}

	pos, err := strategy.Shot(context.Background(), state)

	if err != nil {
		t.Fatal(err)
	}

	if pos != 5 {
		t.Errorf("Ожидали 5, получили %d", pos)
	}
}
