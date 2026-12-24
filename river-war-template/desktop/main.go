package main

import (
	"context"
	"fmt"
	"image/color"
	"net/http"

	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"

	"fyne.io/fyne/v2/theme"
)

var (
	mint  = color.NRGBA{92, 232, 193, 255}
	white = color.NRGBA{232, 244, 255, 255}
	grey  = color.NRGBA{156, 181, 205, 255}
	coral = color.NRGBA{255, 126, 106, 255}
	navy  = color.NRGBA{12, 23, 37, 255}
)

func label(s string, size float32, c color.Color) *canvas.Text {
	t := canvas.NewText(s, c)
	t.TextSize = size
	t.TextStyle.Bold = true
	return t
}

type screen struct {
	setup         bool
	log           []string
	local         *practice
	ctx           context.Context
	root          *fyne.Container
	api           server
	token, notice string
	busy, failed  bool
	game          state
	fleet         fleet
}

func (u *screen) request(path string, value any) {
	if u.busy {
		return
	}
	if u.local != nil {
		u.localAction(path, value)
		return
	}
	u.busy = true
	if path == "hello" {
		u.failed = false
		u.game = state{}
		u.log = nil
	}
	if path == "hello" {
		u.notice = "Подключение…"
		u.draw()
	}
	token := u.token
	go func() {
		next, id, err := u.api.update(u.ctx, path, token, value)
		if u.ctx.Err() != nil {
			return
		}
		fyne.Do(func() {
			if u.ctx.Err() != nil {
				return
			}
			u.busy = false
			u.failed = err != nil
			if err != nil {
				u.notice = err.Error()
				u.draw()
				return
			}
			if path == "state" && next.Status == "wait" && u.game.Status == "wait" {
				return
			}
			if id != u.token || path == "hello" {
				u.log = nil
				u.fleet = fleet{}
				u.notice = ""
			}
			if next.Status == "placement" && u.fleet.size == 0 {
				u.fleet = fleet{size: next.FieldSize, lengths: next.Ships}
			}
			if path == "shoot" {
				u.notice = fmt.Sprintf("Выстрел в клетку %v   /   %s", value, map[string]string{"hit": "Попадание", "miss": "Промах", "sunk": "Корабль потоплен"}[next.Result])
			}
			if path == "placement" || path == "hello" {
				u.notice = ""
			}
			if path != "hello" {
				u.record(u.game, next)
			}
			u.token, u.game = id, next
			u.draw()
		})
	}()
}

func main() {
	a := app.NewWithID("local.riverwar.desktop")
	a.Settings().SetTheme(seaTheme{theme.DarkTheme()})
	a.SetIcon(emblem)
	w := a.NewWindow("River War")
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	u := &screen{ctx: ctx, root: container.NewStack(), api: server{client: &http.Client{Timeout: 5 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}}
	u.draw()
	w.SetContent(container.NewStack(canvas.NewRectangle(navy), u.root))
	w.Resize(fyne.NewSize(1120, 690))
	go func() {
		ticker := time.NewTicker(time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				fyne.Do(func() {
					g := u.game
					if !u.failed && (g.Status == "wait" || g.Status == "placement" && g.IsReady || g.Status == "battle" && !g.YourTurn) {
						u.request("state", nil)
					}
				})
			}
		}
	}()
	w.ShowAndRun()
}
