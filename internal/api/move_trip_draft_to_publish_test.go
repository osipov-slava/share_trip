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
		testClientID := uuid.MustParse("00000000-0000-0000-0000-000000000001")

		trip := repository.Trip{
			ID:             uuid.New(),
			ClientID:       testClientID,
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
		payloadPublish := api.MoveTripDraftToPublishRequest{
			ID: gotTrip.ID,
		}

		respPublish := doRequestWithClientID(t, testApp, http.MethodPost, "/trip/publish", payloadPublish, testClientID.String())
		require.Equal(t, http.StatusCreated, respPublish.StatusCode)

		respBodyPublish := readResponse(t, respPublish)

		var gotPublish api.MoveTripDraftToPublishResponse
		require.NoError(t, json.Unmarshal(respBodyPublish, &gotPublish))
		require.NotEmpty(t, gotPublish.ID)
	})
}

func TestServer_UserHasNoAccess_DraftToPublish(t *testing.T) {
	t.Run("success - пользователь не имеет прав на перевод поездки из черновика в опубликовано", func(t *testing.T) {
		// 1. Создаём поездку в репозитории
		now := time.Now().Truncate(time.Millisecond)
		ownerClientID := uuid.MustParse("11111111-1111-1111-1111-111111111111")
		requesterClientID := uuid.MustParse("22222222-2222-2222-2222-222222222222")

		trip := repository.Trip{
			ID:             uuid.New(),
			ClientID:       ownerClientID,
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

		// 2. Публикуем поездку от имени другого пользователя
		payloadPublish := api.MoveTripDraftToPublishRequest{
			ID: gotTrip.ID,
		}

		respPublish := doRequestWithClientID(t, testApp, http.MethodPost, "/trip/publish", payloadPublish, requesterClientID.String())
		require.Equal(t, http.StatusForbidden, respPublish.StatusCode)
		// убедиться, что ответ = nil
	})
}

func TestServer_ResourceNoExist_DraftToPublish(t *testing.T) {
	t.Run("success - поездка не существует (перевод поездки из черновика в опубликовано)", func(t *testing.T) {
		// 1. Создаём поездку в репозитории
		now := time.Now().Truncate(time.Millisecond)
		testClientID := uuid.MustParse("33333333-3333-3333-3333-333333333333")

		trip := repository.Trip{
			ID:             uuid.New(),
			ClientID:       testClientID,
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

		// 2. Публикуем поездку с несуществующим ID
		payloadPublish := api.MoveTripDraftToPublishRequest{
			ID: uuid.New(),
		}

		respPublish := doRequestWithClientID(t, testApp, http.MethodPost, "/trip/publish", payloadPublish, testClientID.String())
		require.Equal(t, http.StatusNotFound, respPublish.StatusCode)

		// убедиться, что ответ = nil
	})
}

func TestServer_NoCorrectCurrentStatus_DraftToPublish(t *testing.T) {
	t.Run("success - нельзя перевести из текущего статуса (перевод поездки из черновика в опубликовано)", func(t *testing.T) {
		// 1. Создаём поездку в репозитории
		now := time.Now().Truncate(time.Millisecond)
		testClientID := uuid.MustParse("44444444-4444-4444-4444-444444444444")

		trip := repository.Trip{
			ID:             uuid.New(),
			ClientID:       testClientID,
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
		payloadPublish := api.MoveTripDraftToPublishRequest{
			ID: gotTrip.ID,
		}

		respPublish := doRequestWithClientID(t, testApp, http.MethodPost, "/trip/publish", payloadPublish, testClientID.String())
		require.Equal(t, http.StatusConflict, respPublish.StatusCode)

		// убедиться, что ответ = nil
	})
}

func TestServer_StatusWasChangedEarlier_DraftToPublish(t *testing.T) {
	t.Run("success - повторный перевод статуса (перевод поездки из черновика в опубликовано)", func(t *testing.T) {
		// 1. Создаём поездку в репозитории
		now := time.Now().Truncate(time.Millisecond)
		testClientID := uuid.MustParse("55555555-5555-5555-5555-555555555555")

		trip := repository.Trip{
			ID:             uuid.New(),
			ClientID:       testClientID,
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
		payloadPublish := api.MoveTripDraftToPublishRequest{
			ID: gotTrip.ID,
		}

		respPublish := doRequestWithClientID(t, testApp, http.MethodPost, "/trip/publish", payloadPublish, testClientID.String())
		require.Equal(t, http.StatusNoContent, respPublish.StatusCode)

		// убедиться, что ответ = nil
	})
}
