package postgres_repository

import (
	postgres_pool "github.com/GinciuuKitakaze/chat/internal/adapter/repository/postgres/pool"
	core_logger "github.com/GinciuuKitakaze/chat/internal/core/logger"
)

// Repository реализует доступ Chat Service к PostgreSQL.
type Repository struct {
	// pool — интерфейс PostgreSQL-пула.
	// Благодаря интерфейсу Repository не зависит напрямую от pgx.
	pool postgres_pool.Pool

	// logger — логгер для записи ошибок и служебной информации.
	logger *core_logger.Logger
}

// NewRepository создаёт новый PostgreSQL Repository.
func NewRepository(
	pool postgres_pool.Pool,
	logger *core_logger.Logger,
) *Repository {
	return &Repository{
		pool:   pool,
		logger: logger,
	}
}
