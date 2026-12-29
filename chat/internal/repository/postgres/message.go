package postgres_repository

import (
	"context"
	"errors"
	"fmt"
	"uuid"

	postgres_pool "github.com/GinciuuKitakaze/chat/internal/adapter/repository/postgres/pool"
	core_errors "github.com/GinciuuKitakaze/chat/internal/core/errors"
	core_model "github.com/GinciuuKitakaze/chat/internal/core/model"
	repository_mapper "github.com/GinciuuKitakaze/chat/internal/repository/mapper"
	repository_model "github.com/GinciuuKitakaze/chat/internal/repository/model"
)

// CreateMessage сохраняет новое сообщение в чате.
//
// Repository получает уже сформированную core-модель:
// ID сообщения, chatID, senderID и текст формируются в service-слое.
// created_at PostgreSQL заполняет самостоятельно через DEFAULT NOW().
func (r *Repository) CreateMessage(
	ctx context.Context,
	message core_model.Message,
) (core_model.Message, error) {
	// Ограничиваем время выполнения запроса.
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	// Создаём сообщение.
	// created_at PostgreSQL заполнит автоматически.
	query := `
		INSERT INTO messages (
			id,
			chat_id,
			sender_id,
			text
		)
		VALUES ($1, $2, $3, $4)
		RETURNING id, chat_id, sender_id, text, created_at;
	`

	row := r.pool.QueryRow(
		ctx,
		query,
		message.ID,
		message.ChatID,
		message.SenderID,
		message.Text,
	)

	var messageModel repository_model.Message

	err := row.Scan(
		&messageModel.ID,
		&messageModel.ChatID,
		&messageModel.SenderID,
		&messageModel.Text,
		&messageModel.CreatedAt,
	)
	if err != nil {
		// Конфликт уникальности, например повторный ID сообщения.
		if errors.Is(err, postgres_pool.ErrAlreadyExists) {
			return core_model.Message{}, core_errors.ErrAlreadyExists
		}

		return core_model.Message{}, fmt.Errorf(
			"create message: %w",
			err,
		)
	}

	return repository_mapper.MessageToCore(messageModel), nil
}

// GetMessage возвращает сообщение по его ID.
//
// Метод нужен, в частности, service-слою для проверки автора
// перед удалением сообщения.
func (r *Repository) GetMessage(
	ctx context.Context,
	messageID uuid.UUID,
) (core_model.Message, error) {
	// Ограничиваем время выполнения запроса.
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	query := `
		SELECT id, chat_id, sender_id, text, created_at
		FROM messages
		WHERE id = $1;
	`

	row := r.pool.QueryRow(
		ctx,
		query,
		messageID,
	)

	var messageModel repository_model.Message

	err := row.Scan(
		&messageModel.ID,
		&messageModel.ChatID,
		&messageModel.SenderID,
		&messageModel.Text,
		&messageModel.CreatedAt,
	)
	if err != nil {
		// Сообщение с указанным ID не найдено.
		if errors.Is(err, postgres_pool.ErrNoRows) {
			return core_model.Message{}, core_errors.ErrNotFound
		}

		return core_model.Message{}, fmt.Errorf(
			"get message: %w",
			err,
		)
	}

	return repository_mapper.MessageToCore(messageModel), nil
}

// GetMessages возвращает историю сообщений указанного чата.
//
// Сообщения сортируются от новых к старым.
// limit и offset используются для постраничного получения истории.
func (r *Repository) GetMessages(
	ctx context.Context,
	chatID uuid.UUID,
	limit uint64,
	offset uint64,
) ([]core_model.Message, error) {
	// Ограничиваем время выполнения запроса.
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	query := `
		SELECT id, chat_id, sender_id, text, created_at
		FROM messages
		WHERE chat_id = $1
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3;
	`

	rows, err := r.pool.Query(
		ctx,
		query,
		chatID,
		limit,
		offset,
	)
	if err != nil {
		return nil, fmt.Errorf(
			"get messages: %w",
			err,
		)
	}
	defer rows.Close()

	var messageModels []repository_model.Message

	// Последовательно считываем сообщения из результата запроса.
	for rows.Next() {
		var messageModel repository_model.Message

		err := rows.Scan(
			&messageModel.ID,
			&messageModel.ChatID,
			&messageModel.SenderID,
			&messageModel.Text,
			&messageModel.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf(
				"scan message: %w",
				err,
			)
		}

		messageModels = append(
			messageModels,
			messageModel,
		)
	}

	// Проверяем ошибку, которая могла возникнуть
	// во время итерации по строкам результата.
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf(
			"messages rows: %w",
			err,
		)
	}

	return repository_mapper.MessagesToCore(messageModels), nil
}

// DeleteMessage удаляет сообщение по его ID.
//
// Проверка того, имеет ли пользователь право удалить сообщение,
// выполняется выше — в service-слое.
func (r *Repository) DeleteMessage(
	ctx context.Context,
	messageID uuid.UUID,
) error {
	// Ограничиваем время выполнения запроса.
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	query := `
		DELETE FROM messages
		WHERE id = $1;
	`

	tag, err := r.pool.Exec(
		ctx,
		query,
		messageID,
	)
	if err != nil {
		return fmt.Errorf(
			"delete message: %w",
			err,
		)
	}

	// DELETE без совпадений не считается ошибкой PostgreSQL,
	// поэтому отдельно проверяем, было ли удалено сообщение.
	if tag.RowsAffected() == 0 {
		return core_errors.ErrNotFound
	}

	return nil
}
