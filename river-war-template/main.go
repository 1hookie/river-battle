package main

import (
	"river-war-client/internal/api"

	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

// pollInterval — интервал опроса /state (§4.2).
const pollInterval = time.Second

// fatal печатает ошибку в stderr и завершает процесс с кодом 1 (§4.3, §4.5):
// восстановления в цикле нет, поэтому все ошибки равны.
func fatal(stage string, err error) {
	var apiErr *api.APIError
	if errors.As(err, &apiErr) {
		fmt.Fprintf(os.Stderr, "%s: сервер %d: %s\n", stage, apiErr.Code, apiErr.Message)
		os.Exit(1)
	}

	fmt.Fprintf(os.Stderr, "%s: %v\n", stage, err)
	os.Exit(1)
}

func main() {
	// TODO: токен свой, для игры на чужих контейнерах нужен другой.
	const userToken = "11111111-1111-1111-1111-111111111111"
	baseUrl := "http://localhost:8080"
	cli := http.Client{Timeout: 5 * time.Second}

	answer, err := api.PostJSON[api.HelloRequest, api.HelloResponse](&cli, baseUrl+"/hello", api.HelloRequest{
		UserToken: userToken,
		Bot:       true,
	})
	if err != nil {
		fatal("hello", err)
	}
	gameToken := answer.GameToken

	// SIGINT/SIGTERM отменяют контекст — выход с кодом 0 (§4.3).
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	ticker := time.NewTicker(pollInterval)
	defer ticker.Stop()

	var previous api.StateResponse

	var strategy Strategy = &HumanStrategy{}

	for {
		select {
		case <-ctx.Done():
			fmt.Fprintln(os.Stderr, "shutdown: сигнал получен, выходим")
			return
		case <-ticker.C:
			answer, err := api.PostJSON[api.StateRequest, api.StateResponse](&cli, baseUrl+"/state", api.StateRequest{
				UserToken: userToken,
				GameToken: gameToken,
			})
			if err != nil {
				fatal("state", err) // §4.5: упасть с сообщением лучше, чем висеть в цикле
			}
			switch answer.Status {
			case api.StatusWait:
				if previous.Status != api.StatusWait {
					fmt.Println("Ожидание соперника…")
				}
			case api.StatusPlacement:
				if answer.IsReady {
					if previous.Status != api.StatusPlacement || !previous.IsReady {
						fmt.Println("Ожидаем расстановки соперника…")
					}
					break
				}
				placement, err := strategy.Placement(ctx, answer)
				if errors.Is(err, ErrQuit) {
					return
				}
				if err != nil {
					fatal("placement", err)
				}

				_, err = api.PostJSON[api.PlacementRequest, api.StateResponse](
					&cli,
					baseUrl+"/placement",
					api.PlacementRequest{
						UserToken: userToken,
						GameToken: gameToken,
						Placement: placement,
					},
				)

				if err != nil {
					fatal("placement", err)
				}

			case api.StatusBattle:
				if previous.Status != api.StatusBattle || previous.OwnBoard != answer.OwnBoard ||
					previous.EnemyView != answer.EnemyView {
					renderBoards(answer)
				}

				if !answer.YourTurn {
					if previous.Status != api.StatusBattle || previous.YourTurn {
						fmt.Println("Ход соперника…")
					}
					break
				}

				fmt.Println("Ваш ход!")
				shotPos, err := strategy.Shot(ctx, answer)
				if errors.Is(err, ErrQuit) {
					return
				}
				if err != nil {
					fatal("shot", err)
				}

				result, err := api.PostJSON[api.ShootRequest, api.StateResponse](
					&cli, baseUrl+"/shoot", api.ShootRequest{
						UserToken: userToken,
						GameToken: gameToken,
						Position:  &shotPos,
					},
				)
				if err != nil {
					fatal("shoot", err)
				}

				switch result.Result {
				case api.ResultMiss:
					fmt.Println("Промах!")
				case api.ResultHit:
					fmt.Println("Попадание!")
				case api.ResultSunk:
					fmt.Println("Корабль потоплен!")
				}
			case api.StatusFinished:
				renderBoards(answer)
				fmt.Println(answer.Message)
				fmt.Println("Победитель:", answer.WinnerToken)
				return
			default:
				fatal("state", fmt.Errorf("неизвестный статус партии: %q", answer.Status))
			}
			previous = answer
		}
	}
}
