package calendars

import (
	db "github.com/MaraSystems/timesense/db/sqlc"
	"github.com/MaraSystems/timesense/utils"
)

type Handler struct {
	config *utils.Config
	store  db.Store
}

func NewHandler(config *utils.Config, store db.Store) *Handler {
	return &Handler{
		config: config,
		store:  store,
	}
}
