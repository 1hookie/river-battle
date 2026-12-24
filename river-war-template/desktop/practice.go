package main

import (
	"river-war-client/internal/api"

	"math/rand/v2"
	"strings"
)

// В тренировке бот берёт цели из случайной перестановки без повторов.
type practice struct {
	enemy   []byte
	targets []int
}

func (u *screen) train() {
	if u.busy {
		return
	}
	u.log = nil
	u.failed = false
	u.notice = ""
	u.game = state{Status: api.StatusPlacement, FieldSize: 20, Ships: []int{3, 2, 1}}
	u.fleet = fleet{size: 20, lengths: u.game.Ships}
	bot := fleet{size: 20, lengths: u.game.Ships}
	for _, p := range rand.Perm(20) {
		_ = bot.place(p)
		if len(bot.starts) == 3 {
			break
		}
	}
	u.local = &practice{enemy: []byte(bot.board()), targets: rand.Perm(20)}
	u.draw()
}

func strike(board []byte, p int) string {
	if board[p] != '*' {
		board[p] = 'o'
		return "Промах"
	}
	board[p] = 'x'
	for _, step := range []int{-1, 1} {
		for i := p + step; i >= 0 && i < len(board); i += step {
			if board[i] == '*' {
				return "Попадание"
			}
			if board[i] != 'x' {
				break
			}
		}
	}
	return "Корабль потоплен"
}

func (u *screen) localAction(path string, value any) {
	before := u.game
	g := &u.game
	b := u.local
	switch path {
	case "placement":
		g.Status = api.StatusBattle
		g.OwnBoard = u.fleet.board()
		g.EnemyView = strings.Repeat("?", len(b.enemy))
		g.YourTurn = true
		u.notice = ""
	case "shoot":
		p := value.(int)
		if !g.YourTurn || g.EnemyView[p] != '?' {
			return
		}
		result := strike(b.enemy, p)
		view := []byte(g.EnemyView)
		view[p] = b.enemy[p]
		g.EnemyView = string(view)
		g.YourTurn = view[p] == 'x'
		u.notice = "Твой выстрел · " + result
		if !strings.Contains(string(b.enemy), "*") {
			g.Status = api.StatusFinished
			g.Message = "Победа! Флот соперника уничтожен."
		}
	case "state":
		if g.Status != api.StatusBattle || g.YourTurn {
			return
		}
		p := b.targets[0]
		b.targets = b.targets[1:]
		own := []byte(g.OwnBoard)
		u.notice = "Выстрел бота · " + strike(own, p)
		g.OwnBoard = string(own)
		g.YourTurn = own[p] == 'o'
		if !strings.Contains(g.OwnBoard, "*") {
			g.Status = api.StatusFinished
			g.Message = "Поражение. Бот уничтожил твой флот."
		}
	}
	u.record(before, *g)
	u.draw()
}
