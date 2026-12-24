package main

import (
	"river-war-client/internal/api"

	"context"
	"fmt"
	"net/http"
	"strings"
)

type state = api.StateResponse
type fleet struct {
	size            int
	lengths, starts []int
}

func (f fleet) board() string {
	line := []byte(strings.Repeat(" ", f.size))
	for i, start := range f.starts {
		for j := 0; j < f.lengths[i]; j++ {
			line[start+j] = '*'
		}
	}
	return string(line)
}

func (f *fleet) place(start int) error {
	i := len(f.starts)
	if i >= len(f.lengths) {
		return fmt.Errorf("Все корабли на воде")
	}
	end := start + f.lengths[i]
	if start < 0 || end > f.size {
		return fmt.Errorf("Корабль выходит за край поля")
	}
	if strings.Contains(f.board()[max(0, start-1):min(f.size, end+1)], "*") {
		return fmt.Errorf("Оставь между кораблями хотя бы одну клетку")
	}
	f.starts = append(f.starts, start)
	return nil
}

func (f fleet) placement() string {
	parts := make([]string, len(f.starts))
	for i, x := range f.starts {
		parts[i] = fmt.Sprintf("%d:%d", f.lengths[i], x)
	}
	return strings.Join(parts, " ")
}

type server struct {
	player string
	bot    bool
	url    string
	client *http.Client
}

func (s server) update(ctx context.Context, path, token string, value any) (state, string, error) {
	player := s.player
	var reply state
	var err error
	switch path {
	case "hello":
		var hello api.HelloResponse
		hello, err = api.PostJSON[api.HelloRequest, api.HelloResponse](s.client, s.url+"/hello", api.HelloRequest{UserToken: player, Bot: s.bot})
		token = hello.GameToken
	case "placement":
		_, err = api.PostJSON[api.PlacementRequest, state](s.client, s.url+"/placement", api.PlacementRequest{UserToken: player, GameToken: token, Placement: value.(string)})
	case "shoot":
		pos := value.(int)
		reply, err = api.PostJSON[api.ShootRequest, state](s.client, s.url+"/shoot", api.ShootRequest{UserToken: player, GameToken: token, Position: &pos})
	}
	if err != nil {
		return state{}, token, err
	}
	if ctx.Err() != nil {
		return state{}, token, ctx.Err()
	}
	next, err := api.PostJSON[api.StateRequest, state](s.client, s.url+"/state", api.StateRequest{UserToken: player, GameToken: token})
	next.Result = reply.Result
	return next, token, err
}
