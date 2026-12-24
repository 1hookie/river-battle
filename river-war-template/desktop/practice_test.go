package main

import (
	"river-war-client/internal/api"

	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"
	"strings"
	"testing"
)

func TestPractice(t *testing.T) {
	a := test.NewApp()
	defer a.Quit()
	u := screen{root: container.NewStack()}
	u.train()
	for _, p := range []int{0, 5, 10} {
		if err := u.fleet.place(p); err != nil {
			t.Fatal(err)
		}
	}
	u.localAction("placement", nil)
	if strings.Count(string(u.local.enemy), "*") != 6 {
		t.Fatal("неполный флот")
	}
	for i := range 20 {
		if u.game.Status == api.StatusFinished {
			break
		}
		u.localAction("shoot", i)
		for u.game.Status == api.StatusBattle && !u.game.YourTurn {
			u.localAction("state", nil)
		}
	}
	if u.game.Status != api.StatusFinished || u.game.Message == "" {
		t.Fatal("нет результата")
	}
	u.train()
	if len(u.fleet.starts) != 0 || u.game.Status != api.StatusPlacement {
		t.Fatal("ошибка перезапуска")
	}
}
