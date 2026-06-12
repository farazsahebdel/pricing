package graphql

import (
	"pricing/internal/repository"
	"pricing/internal/provider"

	"github.com/rs/zerolog"
)

type Resolver struct {
	repo    repository.Repository
	hub     *provider.Hub
	log     zerolog.Logger
}

func NewResolver(
	repo repository.Repository,
	hub *provider.Hub,
	log zerolog.Logger,
) *Resolver {
	return &Resolver{
		repo: repo,
		hub:  hub,
		log:  log,
	}
}
