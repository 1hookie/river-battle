package main

import (
	"crypto/rand"
	"fmt"
	"net"
	"net/url"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

const localURL = "http://localhost:8080"

func endpoint(input string) (string, error) {
	raw := strings.TrimSpace(input)
	explicit := strings.Contains(raw, "://")
	if !explicit {
		raw = "http://" + raw
	}
	u, err := url.Parse(raw)
	if err != nil || u.Hostname() == "" || (u.Scheme != "http" && u.Scheme != "https") || u.User != nil || (u.Path != "" && u.Path != "/") || u.RawQuery != "" || u.Fragment != "" || strings.HasSuffix(u.Host, ":") || strings.Contains(u.Hostname(), ":") && net.ParseIP(u.Hostname()) == nil {
		return "", fmt.Errorf("Укажи адрес сервера, например 192.168.1.15:8080")
	}
	if p := u.Port(); p != "" {
		n, err := strconv.Atoi(p)
		if err != nil || n < 1 || n > 65535 {
			return "", fmt.Errorf("Порт должен быть от 1 до 65535")
		}
	} else if !explicit {
		u.Host = net.JoinHostPort(u.Hostname(), "8080")
	}
	return u.Scheme + "://" + strings.ToLower(u.Host), nil
}

// Отдельные профили не дают активной игре с ботом перехватить вход в PvP.
func playerID(p fyne.Preferences, address string, bot bool) string {
	key := fmt.Sprintf("player.%t.%s", bot, address)
	if id := p.String(key); id != "" {
		return id
	}
	var b [16]byte
	rand.Read(b[:])
	b[6] = b[6]&15 | 64
	b[8] = b[8]&63 | 128
	id := fmt.Sprintf("%x-%x-%x-%x-%x", b[:4], b[4:6], b[6:8], b[8:10], b[10:])
	p.SetString(key, id)
	return id
}

func (u *screen) connect(address string, bot bool) {
	if u.busy {
		return
	}
	p := fyne.CurrentApp().Preferences()
	if !bot && address != localURL {
		p.SetString("friend.server", address)
	}
	u.setup = false
	u.local = nil
	u.failed = false
	u.game = state{}
	u.log = nil
	u.api = server{url: address, client: u.api.client, player: playerID(p, address, bot), bot: bot}
	u.request("hello", nil)
}

func (u *screen) invite() object {
	host, port, _ := net.SplitHostPort(strings.TrimPrefix(u.api.url, "http://"))
	if host != "localhost" && host != "127.0.0.1" {
		return card(label("Адрес партии", 18, white), body(u.api.url))
	}
	addresses := []string{}
	interfaces, _ := net.Interfaces()
	for _, iface := range interfaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}
		list, _ := iface.Addrs()
		for _, a := range list {
			ip, _, _ := net.ParseCIDR(a.String())
			if ip.To4() != nil && (ip.IsPrivate() || ip.To4()[0] == 100 && ip.To4()[1]&192 == 64) {
				addresses = append(addresses, net.JoinHostPort(ip.String(), port))
			}
		}
	}
	if len(addresses) == 0 {
		return card(body("Передай другу IPv4 своего компьютера и порт " + port + " в общей сети."))
	}
	sel := widget.NewSelect(addresses, nil)
	sel.SetSelectedIndex(0)
	btn := action("Копировать", true, func() {})
	btn.OnTapped = func() { fyne.CurrentApp().Clipboard().SetContent(sel.Selected); btn.SetText("Скопировано") }
	sel.OnChanged = func(string) { btn.SetText("Копировать") }
	return card(label("Передай другу адрес", 20, white), body("Выбери адрес своей Wi-Fi или VPN-сети. Друг вводит его в разделе «Игра с другом»."), gap(6), container.NewBorder(nil, nil, nil, btn, sel))
}

func (u *screen) settings() object {
	input := widget.NewEntry()
	input.SetPlaceHolder("192.168.1.15:8080")
	input.SetText(fyne.CurrentApp().Preferences().String("friend.server"))
	warning := label("", 14, coral)
	submit := func() {
		address, err := endpoint(input.Text)
		if err != nil {
			warning.Text = err.Error()
			warning.Refresh()
			return
		}
		u.connect(address, false)
	}
	input.OnSubmitted = func(string) { submit() }
	return v(label("Игра с другом", 30, white), body("Один запускает сервер, второй подключается к нему. Оба выбирают этот режим."), gap(14),
		card(label("01   /   Если сервер на твоём компьютере", 17, mint), body("Запусти Docker Desktop и выполни docker compose up -d в папке проекта."), body("Нажми кнопку ниже. Адрес для друга появится после подключения."), gap(4), h(action("Подключиться к своему серверу", false, func() { u.connect(localURL, false) }))),
		gap(10), card(label("02   /   Если сервер у друга", 17, mint), body("Введи адрес, который прислал друг. По умолчанию используется порт 8080."), gap(6), input, warning, h(action("Подключиться", true, submit))),
		gap(10), body("Сервер подбирает первого ожидающего игрока. Для игры вдвоём используйте отдельный сервер."))
}
