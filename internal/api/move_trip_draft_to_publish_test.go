package api_test

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"job4j.ru/share_trip/internal/api"
)

func TestServer_MoveTripDraftToPublish(t *testing.T) {
	t.Run("success - перевод поездки из черновика в опубликовано", func(t *testing.T) {
		// 1. Создаём поездку
		payload := api.CreateTripRequest{
			ClientID:  uuid.New(),
			FromPoint: "From City(MoveTripDraftToPublish)",
			ToPoint:   "To City",
			// Глубина разрядов после точки отличается в приложении и БД
			DepartureTime:  time.Now().AddDate(0, 0, 1).Truncate(time.Millisecond),
			AvailableSeats: 3,
		}

		resp := doRequest(t, testApp, http.MethodPost, "/trip/create", payload)
		require.Equal(t, http.StatusCreated, resp.StatusCode)

		respBody := readResponse(t, resp)

		var gotTrip api.CreateTripResponse
		require.NoError(t, json.Unmarshal(respBody, &gotTrip))

		// 2. Публикуем поездку
		payloadPublish := api.MoveTripDraftToPublishModelRequest{
			ID:       gotTrip.ID,
			ClientID: gotTrip.ClientID,
		}

		respPublish := doRequest(t, testApp, http.MethodPost, "/trip/publish", payloadPublish)
		require.Equal(t, http.StatusCreated, respPublish.StatusCode)

		respBodyPublish := readResponse(t, respPublish)

		var gotPublish api.MoveTripDraftToPublishModelResponse
		require.NoError(t, json.Unmarshal(respBodyPublish, &gotPublish))
		require.NotEmpty(t, gotPublish.ID)
	})
}
