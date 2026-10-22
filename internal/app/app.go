package app

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/evandrorm89/FanFlex-Backend-Go/internal/api"
	"github.com/evandrorm89/FanFlex-Backend-Go/internal/middleware"
	"github.com/evandrorm89/FanFlex-Backend-Go/internal/store"
	"github.com/evandrorm89/FanFlex-Backend-Go/migrations"
)

type Application struct {
	Logger       *log.Logger
	ShowHandler  *api.ShowHandler
	UserHandler  *api.UserHandler
	TokenHandler *api.TokenHandler
	Middleware   middleware.UserMiddleware
	DB           *sql.DB
}

func NewApplication() (*Application, error) {
	pgDB, err := store.Open()
	if err != nil {
		return nil, err
	}

	err = store.MigrateFS(pgDB, migrations.FS, ".")
	if err != nil {
		panic(err)
	}

	logger := log.New(os.Stdout, "", log.Ldate|log.Ltime)

	// our stores will go here
	showStore := store.NewPostgresShowStore(pgDB)
	userStore := store.NewPostgresUserStore(pgDB)
	tokenStore := store.NewPostgresTokenStore(pgDB)

	// our handler will go here
	showHandler := api.NewShowHandler(showStore)
	userHandler := api.NewUserHandler(userStore, logger)
	tokenHandler := api.NewTokenHandler(tokenStore, userStore, logger)
	middlewareHandler := middleware.UserMiddleware{UserStore: userStore}

	app := &Application{
		Logger:       logger,
		ShowHandler:  showHandler,
		UserHandler:  userHandler,
		TokenHandler: tokenHandler,
		Middleware:   middlewareHandler,
		DB:           pgDB,
	}

	return app, nil
}

func (a *Application) HealthCheck(w http.ResponseWriter, r *http.Request) {
	fmt.Fprint(w, "Status is available\n")
}
