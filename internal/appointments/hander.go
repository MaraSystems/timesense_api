package appointments

import (
	db "github.com/MaraSystems/timesense/db/sqlc"
	"github.com/MaraSystems/timesense/utils"
	"github.com/redis/go-redis/v9"
)

// Handler provides appointment-related RPC service handlers.
type Handler struct {
	config *utils.Config
	store  db.Store
	cache  *redis.Client
}

// NewHandler creates a new appointment handler with the given dependencies.
func NewHandler(config *utils.Config, store db.Store, cache *redis.Client) *Handler {
	return &Handler{
		config: config,
		store:  store,
		cache:  cache,
	}
}
