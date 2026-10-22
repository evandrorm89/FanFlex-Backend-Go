package routes

import (
	"github.com/evandrorm89/FanFlex-Backend-Go/internal/app"
	"github.com/go-chi/chi/v5"
)

func SetupRoutes(app *app.Application) *chi.Mux {
	r := chi.NewRouter()

	r.Group(func(r chi.Router) {
		r.Use(app.Middleware.Authenticate)

		r.Put("/users/{id}", app.Middleware.RequireUser(app.UserHandler.HandleUpdateUserByID))
		r.Delete("/users/{id}", app.Middleware.RequireUser(app.UserHandler.HandleDeleteUserByID))
		r.Get("/shows/{id}", app.Middleware.RequireUser(app.ShowHandler.HandleGetShowByID))
		r.Post("/shows", app.Middleware.RequireUser(app.ShowHandler.HandleCreateShow))
	})

	r.Get("/health", app.HealthCheck)

	r.Post("/users", app.UserHandler.HandleCreateUser)
	r.Post("/tokens/authentication", app.TokenHandler.HandleCreateToken)

	return r
}
