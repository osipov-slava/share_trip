package api_test

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"job4j.ru/share_trip/internal/api"
	"job4j.ru/share_trip/internal/domain"
)

func TestServer_CreateTrip(t *testing.T) {
	t.Run("success - создание поездки", func(t *testing.T) {
		payload := api.CreateTripRequest{
			ClientID:  uuid.New(),
			FromPoint: "From City(CreateTrip)",
			ToPoint:   "To City",
			// Глубина разрядов после точки отличается в приложении и БД
			DepartureTime:  time.Now().AddDate(0, 0, 1).Truncate(time.Millisecond),
			AvailableSeats: 4,
		}

		resp := doRequest(t, testApp, http.MethodPost, "/trip/create", payload)
		require.Equal(t, http.StatusCreated, resp.StatusCode)

		respBody := readResponse(t, resp)

		var got api.CreateTripResponse
		require.NoError(t, json.Unmarshal(respBody, &got))

		require.Equal(t, payload.ClientID, got.ClientID)
		require.Equal(t, payload.FromPoint, got.FromPoint)
		require.Equal(t, payload.ToPoint, got.ToPoint)
		require.Equal(t, payload.DepartureTime.UTC(), got.DepartureTime.UTC())
		require.Equal(t, payload.AvailableSeats, got.AvailableSeats)
		require.Equal(t, domain.TripStatusDraft, got.Status)
		require.NotEmpty(t, got.ID)
		require.NotEmpty(t, got.CreatedAt)
	})
}
