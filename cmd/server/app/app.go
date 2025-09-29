package app

import (
	"github.com/haskekareem/sauri"
	"myapp/internal/controller"
	"myapp/internal/middleware"
	"myapp/internal/model"
)

type Application struct {
	AppSauri      *sauri.Sauri
	AppController *controller.Controller
	Models        model.Models
	Middleware    *middleware.Middleware
}
