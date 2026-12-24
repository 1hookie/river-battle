package main

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/theme"
	"image/png"
	"os"
	"testing"
)

func TestPreview(t *testing.T) {
	if os.Getenv("PREVIEW") == "" {
		t.Skip()
	}
	if err := os.MkdirAll("build", 0755); err != nil {
		t.Fatal(err)
	}
	a := test.NewApp()
	defer a.Quit()
	a.Settings().SetTheme(seaTheme{theme.DarkTheme()})
	u := screen{root: container.NewStack()}
	u.draw()
	w := test.NewWindow(container.NewStack(canvas.NewRectangle(navy), u.root))
	defer w.Close()
	snap := func(name string) {
		w.Resize(fyne.NewSize(1120, 690))
		f, err := os.Create("build/" + name + ".png")
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		if err := png.Encode(f, w.Canvas().Capture()); err != nil {
			t.Fatal(err)
		}
	}
	snap("Start")
	u.setup = true
	u.draw()
	snap("Network")
	u.setup = false
	u.api.url = localURL
	u.game.Status = "wait"
	u.draw()
	snap("Waiting")
	u.train()
	u.fleet.place(0)
	u.draw()
	snap("Fleet")
	u.fleet.place(6)
	u.fleet.place(14)
	u.localAction("placement", nil)
	u.game.EnemyView = "o?xx?o??????????????"
	u.game.OwnBoard = "*xx  o**   o  *     "
	u.log = []string{"Ты  /  03    попадание", "Ты  /  02    попадание", "Бот  /  11    промах"}
	u.draw()
	snap("Battle")
}
