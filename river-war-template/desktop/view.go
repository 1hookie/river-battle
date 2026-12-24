package main

import (
	"fmt"
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"image/color"
	"strings"
)

type seaTheme struct{ fyne.Theme }

func (t seaTheme) Color(n fyne.ThemeColorName, v fyne.ThemeVariant) color.Color {
	switch n {
	case theme.ColorNameDisabled:
		return grey
	case theme.ColorNamePrimary:
		return mint
	case theme.ColorNameButton:
		return rgb(0x244158)
	case theme.ColorNameForegroundOnPrimary:
		return navy
	case theme.ColorNameForeground:
		return white
	case theme.ColorNameHover:
		return rgb(0x356778)
	}
	return t.Theme.Color(n, v)
}

type object = fyne.CanvasObject

func pad(x, y float32, o object) object {
	return container.New(layout.NewCustomPaddedLayout(y, y, x, x), o)
}
func box(c color.Color, r float32, o object) object {
	b := canvas.NewRectangle(c)
	b.CornerRadius = r
	return container.NewStack(b, o)
}
func card(o ...object) object { return box(rgb(0x13263a), 12, pad(18, 15, container.NewVBox(o...))) }
func body(s string) object    { t := label(s, 15, grey); t.TextStyle.Bold = false; return t }
func gap(h float32) object {
	b := canvas.NewRectangle(color.Transparent)
	b.SetMinSize(fyne.NewSize(1, h))
	return b
}
func h(o ...object) *fyne.Container { return container.NewHBox(o...) }
func v(o ...object) *fyne.Container { return container.NewVBox(o...) }
func space() object                 { return layout.NewSpacer() }
func action(text string, primary bool, fn func()) *widget.Button {
	b := widget.NewButton(text, fn)
	if primary {
		b.Importance = widget.HighImportance
	}
	return b
}
func tag(s string) object { return box(rgb(0x163b42), 6, pad(12, 5, label(s, 13, mint))) }
func (u *screen) row(title, line string, own, active bool) object {
	cells := container.NewGridWithColumns(len(line))
	for pos := 0; pos < len(line); pos++ {
		ch := line[pos]
		bg, fg, symbol := rgb(0x1c344b), grey, "·"
		switch ch {
		case '*':
			bg, fg, symbol = rgb(0x175250), mint, "■"
		case 'x':
			bg, fg, symbol = rgb(0x572f3b), coral, "×"
		case 'o':
			symbol = "•"
			fg = white
			bg = rgb(0x243245)
		case '?':
			symbol = "?"
		}
		height := gap(46)
		var cell object = box(bg, 6, container.NewStack(height, container.NewCenter(label(symbol, 22, fg))))
		if own && !active && ch == ' ' {
			cell = box(bg, 6, height)
		}
		if ch == '*' {
			cell = box(bg, 6, container.NewStack(height, container.NewCenter(shipMark())))
		}
		allowed := active
		if own && active {
			draft := u.fleet
			draft.starts = append([]int(nil), draft.starts...)
			allowed = draft.place(pos) == nil
		}
		if allowed && (ch == '?' || ch == ' ') {
			mark := "+"
			if !own {
				mark = ""
			}
			button := action(mark, false, func() {
				if u.busy {
					return
				}
				if own {
					u.notice = ""
					if err := u.fleet.place(pos); err != nil {
						u.notice = err.Error()
					}
					u.draw()
				} else {
					u.request("shoot", pos)
				}
			})
			if !own {
				button.SetIcon(targetIcon)
			}
			cell = container.NewStack(height, button)
		}
		cells.Add(v(container.NewCenter(label(fmt.Sprintf("%02d", pos), 13, grey)), cell))
	}
	detail := fmt.Sprintf("Попаданий    %d", strings.Count(line, "x"))
	if own {
		detail = fmt.Sprintf("Целых палуб    %d", strings.Count(line, "*"))
	}
	if u.game.Status == "placement" {
		detail = fmt.Sprintf("На воде    %d / %d", len(u.fleet.starts), len(u.fleet.lengths))
	}
	return card(h(label(title, 18, white), space(), label(detail, 14, mint)), gap(3), cells)
}

func (u *screen) draw() {
	g := u.game
	start := func() {
		if !u.busy {
			u.local = nil
			u.request("hello", nil)
		}
	}
	mode := "ГЛАВНОЕ МЕНЮ"
	if u.setup {
		mode = "ИГРА С ДРУГОМ"
	} else if u.local != nil {
		mode = "ТРЕНИРОВКА"
	} else if g.Status != "" || u.failed || u.busy {
		mode = "СЕРВЕР  /  БОТ"
		if !u.api.bot {
			mode = "ИГРА С ДРУГОМ"
		}
	}
	logo := canvas.NewImageFromResource(emblem)
	logo.SetMinSize(fyne.NewSize(36, 36))
	head := h(logo, pad(7, 3, label("RIVER WAR", 21, white)), space(), container.NewCenter(tag(mode)))
	if g.Status != "" || u.failed || u.setup {
		head.Add(action("В меню", false, func() {
			if !u.busy {
				*u = screen{ctx: u.ctx, root: u.root, api: u.api}
				u.draw()
			}
		}))
	}
	area := v(head, gap(12))
	foot := h(body("Речной бой"), space(), body("Правила партии   /   1 на 1"))
	switch {
	case u.setup:
		area.Add(u.settings())
		foot = h(body("Идентификатор игрока сохраняется автоматически на этом устройстве."))
	case u.busy && g.Status == "":
		area.Add(card(label("Подключаемся к серверу", 22, mint), body(u.api.url)))
	case u.failed:
		area.Add(card(label("Ошибка подключения или игры", 24, coral), body("Проверь доступ к серверу "+u.api.url), gap(8), h(action("Повторить подключение", true, start), action("Игра с другом", false, func() { u.setup = true; u.notice = ""; u.draw() }))))
	case g.Status == "":
		intro := v(space(), label("ТАКТИЧЕСКАЯ ИГРА    /    1 × 1", 13, mint), label("Речной бой", 46, white), body("Расставь флот на реке и найди корабли"), body("соперника раньше, чем он найдёт твои."), space())
		area.Add(container.NewStack(banner(), pad(32, 18, intro)))
		area.Add(gap(18))
		area.Add(label("Выбери режим", 19, white))
		area.Add(gap(6))
		area.Add(container.NewGridWithColumns(3,
			card(label("01    /    ЛОКАЛЬНО", 12, mint), label("Тренировка", 23, white), body("Без сети и таймера."), gap(10), action("Начать тренировку", false, u.train)),
			card(label("02    /    ПО СЕТИ", 12, mint), label("Игра с другом", 23, white), body("Общая Wi-Fi или VPN-сеть."), gap(10), action("Настроить подключение", true, func() { u.setup = true; u.draw() })),
			card(label("03    /    СЕРВЕР", 12, coral), label("Партия с ботом", 23, white), body("Локальный сервер Docker."), gap(10), action("Играть с ботом", false, func() { u.connect(localURL, true) }))))
		foot = h(label("КАК ИГРАТЬ", 13, mint), space(), body("20 клеток"), space(), body("3 корабля"), space(), body("6 палуб"), space(), body("Попадание даёт ещё один ход"))
	case g.Status == "wait" || g.Status == "placement" && g.IsReady:
		area.Add(container.NewStack(banner(), pad(30, 25, v(space(), label("Ждём соперника…", 26, white), space()))))
		if g.Status == "wait" && !u.api.bot {
			area.Add(gap(10))
			area.Add(u.invite())
			foot = h(body("Подключено   /   "+u.api.url), space(), body("Ожидание второго игрока"))
		}
	case g.Status == "placement":
		f := u.fleet
		n := len(f.starts)
		done := n == len(f.lengths)
		title := "Флот готов к бою"
		if !done {
			title = fmt.Sprintf("Выбери начало корабля   •   Длина %d", f.lengths[n])
		}
		area.Add(gap(10))
		area.Add(label("Расстановка флота", 29, white))
		area.Add(body("Корабли занимают клетки вправо. Оставляй хотя бы одну свободную клетку между ними."))
		area.Add(gap(12))
		ships := container.NewGridWithColumns(len(f.lengths))
		for i, size := range f.lengths {
			status, c := "В резерве", grey
			if i < n {
				status = fmt.Sprintf("На воде   /   %02d – %02d", f.starts[i], f.starts[i]+size-1)
				c = mint
			} else if i == n {
				status = "Размести сейчас"
				c = rgb(0xffbf85)
			}
			blocks := h()
			for range size {
				b := canvas.NewRectangle(c)
				b.CornerRadius = 3
				b.SetMinSize(fyne.NewSize(31, 13))
				blocks.Add(b)
			}
			ships.Add(card(h(label(fmt.Sprintf("Корабль %02d", i+1), 16, white), space(), container.NewCenter(blocks)), gap(5), label(status, 14, c)))
		}
		area.Add(ships)
		area.Add(gap(12))
		area.Add(u.row(title, f.board(), true, !done))
		area.Add(gap(8))
		undo := action("Отменить последний", false, func() {
			if !u.busy && n > 0 {
				u.fleet.starts = f.starts[:n-1]
				u.notice = ""
				u.draw()
			}
		})
		reset := action("Сбросить", false, func() {
			if !u.busy {
				u.fleet.starts = nil
				u.notice = ""
				u.draw()
			}
		})
		send := action("    В бой    ", true, func() { u.request("placement", f.placement()) })
		if !done {
			send.Disable()
		}
		if n == 0 {
			undo.Disable()
			reset.Disable()
		}
		area.Add(h(undo, reset, space(), send))
		area.Add(gap(14))
		area.Add(body("Знак + отмечает доступные позиции. Точки показывают, где корабль не поместится."))
		foot = h(body("После начала боя изменить расстановку нельзя."))
	default:
		live := g.Status == "battle"
		turn := "Ход соперника"
		if !live {
			turn = g.Message
		} else if g.YourTurn {
			turn = "Твой ход  /  Выбери цель"
		}
		hits := strings.Count(g.EnemyView, "x")
		shots := hits + strings.Count(g.EnemyView, "o")
		area.Add(gap(10))
		area.Add(label(turn, 23, white))
		area.Add(gap(12))
		if len(g.EnemyView) > 0 {
			area.Add(u.row("Флот соперника", g.EnemyView, false, live && g.YourTurn))
		}
		area.Add(gap(14))
		if len(g.OwnBoard) > 0 {
			area.Add(u.row("Твой флот", g.OwnBoard, true, false))
		}
		area.Add(gap(14))
		accuracy := "—"
		if shots > 0 {
			accuracy = fmt.Sprintf("%.0f%%", 100*float64(hits)/float64(shots))
		}
		area.Add(card(h(body("Выстрелов"), label(fmt.Sprint(shots), 16, white), space(), body("Точность"), label(accuracy, 16, mint), space(), body("Неизвестных клеток"), label(fmt.Sprint(strings.Count(g.EnemyView, "?")), 16, white))))
		foot = h(shipMark(), label("Корабль", 14, mint), space(), label("×   Попадание", 14, coral), space(), label("•   Промах", 14, white), space(), label("Прицел   /   доступная цель", 14, grey))
		if len(u.log) > 0 {
			events := h(label("ПОСЛЕДНИЕ ВЫСТРЕЛЫ", 12, grey))
			for i, event := range u.log {
				col := grey
				if i == 0 {
					col = white
				}
				events.Add(space())
				events.Add(label(event, 14, col))
			}
			area.Add(pad(4, 8, events))
		}
		if !live {
			again := start
			if u.local != nil {
				again = u.train
			}
			area.Add(h(space(), action("Новая партия", true, again)))
		}
	}
	if u.notice != "" && (u.failed || len(u.log) == 0 || g.Status == "placement") {
		msg := widget.NewLabel(u.notice)
		msg.Wrapping = fyne.TextWrapWord
		area.Add(msg)
	}
	area.Add(space())
	area.Add(widget.NewSeparator())
	area.Add(foot)
	u.root.Objects = []fyne.CanvasObject{pad(24, 18, area)}
	u.root.Refresh()
}

// Сравнение полей учитывает сразу несколько попаданий за один опрос.
func (u *screen) record(before, after state) {
	enemy := "Бот"
	if u.local == nil && !u.api.bot {
		enemy = "Соперник"
	}
	for _, side := range []struct{ name, old, line string }{{"Ты", before.EnemyView, after.EnemyView}, {enemy, before.OwnBoard, after.OwnBoard}} {
		if len(side.old) != len(side.line) {
			continue
		}
		for i := range side.line {
			if side.line[i] == side.old[i] {
				continue
			}
			result := "промах"
			if side.line[i] == 'x' {
				result = "попадание"
			} else if side.line[i] != 'o' {
				continue
			}
			if side.name == "Ты" && (after.Result == "sunk" || strings.Contains(u.notice, "потоплен")) {
				result = "потоплен"
			}
			u.log = append([]string{fmt.Sprintf("%s  /  %02d    %s", side.name, i, result)}, u.log...)
			u.log = u.log[:min(3, len(u.log))]
		}
	}
}
