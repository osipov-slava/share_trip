package api_test

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/require"
)

// doRequest отправляет JSON-запрос к тестовому серверу и возвращает ответ.
// Вызывает t.Fatal при любой ошибке, закрывает тело ответа через t.Cleanup.
func doRequest(t *testing.T, app *fiber.App, method, url string, body interface{}) *http.Response {
	t.Helper()

	payload, err := json.Marshal(body)
	require.NoError(t, err)

	req, err := http.NewRequest(method, url, bytes.NewReader(payload))
	require.NoError(t, err)
	req.Host = "localhost"
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req, -1)
	require.NoError(t, err)

	t.Cleanup(func() { require.NoError(t, resp.Body.Close()) })

	return resp
}

// doRequestWithClientID отправляет JSON-запрос с указанным client_id в заголовке X-Test-Client-ID.
func doRequestWithClientID(t *testing.T, app *fiber.App, method, url string, body interface{}, clientID string) *http.Response {
	t.Helper()

	payload, err := json.Marshal(body)
	require.NoError(t, err)

	req, err := http.NewRequest(method, url, bytes.NewReader(payload))
	require.NoError(t, err)
	req.Host = "localhost"
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Test-Client-ID", clientID)

	resp, err := app.Test(req, -1)
	require.NoError(t, err)

	t.Cleanup(func() { require.NoError(t, resp.Body.Close()) })

	return resp
}

// readResponse читает и возвращает тело ответа.
func readResponse(t *testing.T, resp *http.Response) []byte {
	t.Helper()

	body, err := io.ReadAll(resp.Body)
	require.NoError(t, err)

	return body
}
