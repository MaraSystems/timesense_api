package appointments

import (
	db "github.com/MaraSystems/timesense/db/sqlc"
	"github.com/MaraSystems/timesense/utils"
	"github.com/redis/go-redis/v9"
)

type Handler struct {
	config *utils.Config
	store  db.Store
	cache  *redis.Client
}

func NewHandler(config *utils.Config, store db.Store, cache *redis.Client) *Handler {
	return &Handler{
		config: config,
		store:  store,
		cache:  cache,
	}
}
