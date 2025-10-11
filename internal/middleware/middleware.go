package middleware

import (
	"github.com/haskekareem/sauri"
	"myapp/internal/model"
)

type Middleware struct {
	AppSauri *sauri.Sauri
	Models   model.Models
}
