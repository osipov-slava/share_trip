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
	"job4j.ru/share_trip/internal/repository"
)

func TestServer_MoveTripDraftToPublish(t *testing.T) {
	t.Run("success - перевод поездки из черновика в опубликовано", func(t *testing.T) {
		// 1. Создаём поездку в репозитории
		now := time.Now().Truncate(time.Millisecond)

		trip := repository.Trip{
			ID:             uuid.New(),
			ClientID:       uuid.New(),
			FromPoint:      "From City(MoveTripDraftToPublish)",
			ToPoint:        "To City",
			DepartureTime:  now.AddDate(0, 0, 1),
			AvailableSeats: 3,
			Status:         domain.TripStatusDraft,
			CreatedAt:      now,
		}

		tx, err := testPool.Begin(t.Context())
		require.NoError(t, err)
		defer func() { _ = tx.Rollback(t.Context()) }()

		gotTrip, err := testServer.Repository.CreateTrip(t.Context(), tx, trip)
		require.NoError(t, err)
		require.NotNil(t, gotTrip)
		require.NoError(t, tx.Commit(t.Context()))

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

func TestServer_UserHasNoAccess_DraftToPublish(t *testing.T) {
	t.Run("success - пользователь не имеет прав на перевод поездки из черновика в опубликовано", func(t *testing.T) {
		// 1. Создаём поездку в репозитории
		now := time.Now().Truncate(time.Millisecond)

		trip := repository.Trip{
			ID:             uuid.New(),
			ClientID:       uuid.New(),
			FromPoint:      "From City(MoveTripDraftToPublish)",
			ToPoint:        "To City",
			DepartureTime:  now.AddDate(0, 0, 1),
			AvailableSeats: 3,
			Status:         domain.TripStatusDraft,
			CreatedAt:      now,
		}

		tx, err := testPool.Begin(t.Context())
		require.NoError(t, err)
		defer func() { _ = tx.Rollback(t.Context()) }()

		gotTrip, err := testServer.Repository.CreateTrip(t.Context(), tx, trip)
		require.NoError(t, err)
		require.NotNil(t, gotTrip)
		require.NoError(t, tx.Commit(t.Context()))

		// 2. Публикуем поездку
		payloadPublish := api.MoveTripDraftToPublishModelRequest{
			ID:       gotTrip.ID,
			ClientID: uuid.New(),
		}

		respPublish := doRequest(t, testApp, http.MethodPost, "/trip/publish", payloadPublish)
		require.Equal(t, http.StatusForbidden, respPublish.StatusCode)
		// убедиться, что ответ = nil
	})
}

func TestServer_ResourceNoExist_DraftToPublish(t *testing.T) {
	t.Run("success - поездка не существует (перевод поездки из черновика в опубликовано)", func(t *testing.T) {
		// 1. Создаём поездку в репозитории
		now := time.Now().Truncate(time.Millisecond)

		trip := repository.Trip{
			ID:             uuid.New(),
			ClientID:       uuid.New(),
			FromPoint:      "From City(MoveTripDraftToPublish)",
			ToPoint:        "To City",
			DepartureTime:  now.AddDate(0, 0, 1),
			AvailableSeats: 3,
			Status:         domain.TripStatusDraft,
			CreatedAt:      now,
		}

		tx, err := testPool.Begin(t.Context())
		require.NoError(t, err)
		defer func() { _ = tx.Rollback(t.Context()) }()

		gotTrip, err := testServer.Repository.CreateTrip(t.Context(), tx, trip)
		require.NoError(t, err)
		require.NotNil(t, gotTrip)
		require.NoError(t, tx.Commit(t.Context()))

		// 2. Публикуем поездку
		payloadPublish := api.MoveTripDraftToPublishModelRequest{
			ID:       uuid.New(),
			ClientID: gotTrip.ClientID,
		}

		respPublish := doRequest(t, testApp, http.MethodPost, "/trip/publish", payloadPublish)
		require.Equal(t, http.StatusNotFound, respPublish.StatusCode)

		// убедиться, что ответ = nil
	})
}

func TestServer_NoCorrectCurrentStatus_DraftToPublish(t *testing.T) {
	t.Run("success - нельзя перевести из текущего статуса (перевод поездки из черновика в опубликовано)", func(t *testing.T) {
		// 1. Создаём поездку в репозитории
		now := time.Now().Truncate(time.Millisecond)

		trip := repository.Trip{
			ID:             uuid.New(),
			ClientID:       uuid.New(),
			FromPoint:      "From City(MoveTripDraftToPublish)",
			ToPoint:        "To City",
			DepartureTime:  now.AddDate(0, 0, 1),
			AvailableSeats: 3,
			Status:         domain.TripStatusCancelled,
			CreatedAt:      now,
		}

		tx, err := testPool.Begin(t.Context())
		require.NoError(t, err)
		defer func() { _ = tx.Rollback(t.Context()) }()

		gotTrip, err := testServer.Repository.CreateTrip(t.Context(), tx, trip)
		require.NoError(t, err)
		require.NotNil(t, gotTrip)
		require.NoError(t, tx.Commit(t.Context()))

		// 2. Публикуем поездку
		payloadPublish := api.MoveTripDraftToPublishModelRequest{
			ID:       gotTrip.ID,
			ClientID: gotTrip.ClientID,
		}

		respPublish := doRequest(t, testApp, http.MethodPost, "/trip/publish", payloadPublish)
		require.Equal(t, http.StatusConflict, respPublish.StatusCode)

		// убедиться, что ответ = nil
	})
}

func TestServer_StatusWasChangedEarlier_DraftToPublish(t *testing.T) {
	t.Run("success - повторный перевод статуса (перевод поездки из черновика в опубликовано)", func(t *testing.T) {
		// 1. Создаём поездку в репозитории
		now := time.Now().Truncate(time.Millisecond)

		trip := repository.Trip{
			ID:             uuid.New(),
			ClientID:       uuid.New(),
			FromPoint:      "From City(MoveTripDraftToPublish)",
			ToPoint:        "To City",
			DepartureTime:  now.AddDate(0, 0, 1),
			AvailableSeats: 3,
			Status:         domain.TripStatusPublished,
			CreatedAt:      now,
		}

		tx, err := testPool.Begin(t.Context())
		require.NoError(t, err)
		defer func() { _ = tx.Rollback(t.Context()) }()

		gotTrip, err := testServer.Repository.CreateTrip(t.Context(), tx, trip)
		require.NoError(t, err)
		require.NotNil(t, gotTrip)
		require.NoError(t, tx.Commit(t.Context()))

		// 2. Публикуем поездку
		payloadPublish := api.MoveTripDraftToPublishModelRequest{
			ID:       gotTrip.ID,
			ClientID: gotTrip.ClientID,
		}

		respPublish := doRequest(t, testApp, http.MethodPost, "/trip/publish", payloadPublish)
		require.Equal(t, http.StatusNoContent, respPublish.StatusCode)

		// убедиться, что ответ = nil
	})
}
