package api

import (
	"github.com/gofiber/fiber/v2"
	"job4j.ru/share_trip/internal/middleware"
)

func (s *Server) Route(route fiber.Router) {
	route.Get("/ready", s.Ready)
	route.Get("/trip",
		middleware.RequireClientRole(s.keycloakClientID, "client"),
		s.GetTrip,
	)
	route.Post("/trip/create",
		middleware.RequireClientRole(s.keycloakClientID, "client"),
		s.CreateTrip,
	)
	route.Post("/trip/publish",
		middleware.RequireClientRole(s.keycloakClientID, "client"),
		s.MoveTripDraftToPublish,
	)
}
