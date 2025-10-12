package route

import (
	"github.com/go-chi/chi/v5"
	"myapp/cmd/server/app"
	"net/http"
)

func Routes(a *app.Application) *chi.Mux {
	// middleware must come before any routes

	// add routes all here

	a.AppSauri.Router.Get("/", a.AppController.Home)

	// static routes
	fileServer := http.FileServer(http.Dir("./public"))
	a.AppSauri.Router.Handle("/public/*", http.StripPrefix("/public", fileServer))

	return a.AppSauri.Router
}
