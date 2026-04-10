package users

import (
	db "github.com/MaraSystems/timesense/db/sqlc"
	"github.com/MaraSystems/timesense/utils"
	"github.com/redis/go-redis/v9"
)

// Handler provides user-related RPC service handlers.
type Handler struct {
	config     *utils.Config
	store      db.Store
	cache      *redis.Client
	tokenMaker *utils.TokenMaker
}

// NewHandler creates a new user handler with the given dependencies.
func NewHandler(config *utils.Config, store db.Store, cache *redis.Client, tokenMaker *utils.TokenMaker) *Handler {
	return &Handler{
		config:     config,
		store:      store,
		cache:      cache,
		tokenMaker: tokenMaker,
	}
}
