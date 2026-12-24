package api

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
)

func PostJSON[Req, Resp any](cli *http.Client, url string, body Req) (Resp, error) {
	var zero Resp
	payload, err := json.Marshal(body)
	if err != nil {
		return zero, err
	}

	req, err := http.NewRequest(http.MethodPost, url, bytes.NewReader(payload))
	if err != nil {
		return zero, err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := cli.Do(req)
	if err != nil {
		return zero, err
	}
	defer resp.Body.Close()

	answerBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return zero, err
	}

	if resp.StatusCode != http.StatusOK {
		return zero, &APIError{Code: resp.StatusCode, Message: errorText(answerBody)}
	}

	var answer Resp
	if err = json.Unmarshal(answerBody, &answer); err != nil {
		return zero, err
	}

	return answer, nil
}

// errorText достаёт message из тела ошибки (§3.6); пустая строка, если тела нет.
func errorText(body []byte) string {
	var e struct {
		Message string `json:"message"`
	}
	_ = json.Unmarshal(body, &e)
	return e.Message
}
