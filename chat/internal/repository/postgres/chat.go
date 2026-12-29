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

// CreateChat создаёт чат и добавляет его участников.
//
// Чат и участники создаются в одной транзакции:
// если добавление хотя бы одного участника завершится ошибкой,
// созданный чат также будет откатан.
func (r *Repository) CreateChat(
	ctx context.Context,
	chat core_model.Chat,
	members []core_model.ChatMember,
) (core_model.Chat, error) {

	// Ограничиваем время выполнения всей операции.
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	// Открываем транзакцию.
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return core_model.Chat{}, fmt.Errorf("begin transaction: %w", err)
	}

	// Если до Commit произойдёт ошибка,
	// откатываем все изменения транзакции.
	defer tx.Rollback(ctx)

	// Создаём запись чата.
	// created_at PostgreSQL заполнит через DEFAULT NOW().
	query := `
		INSERT INTO chats (
			id,
			type
		)
		VALUES ($1, $2)
		RETURNING id, type, created_at;
	`

	row := tx.QueryRow(
		ctx,
		query,
		chat.ID,
		chat.Type,
	)

	var chatModel repository_model.Chat

	err = row.Scan(
		&chatModel.ID,
		&chatModel.Type,
		&chatModel.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, postgres_pool.ErrAlreadyExists) {
			return core_model.Chat{}, core_errors.ErrAlreadyExists
		}

		return core_model.Chat{}, fmt.Errorf("create chat: %w", err)
	}

	// Добавляем участников созданного чата.
	//
	// Используем chat.ID, а не member.ChatID,
	// чтобы все участники гарантированно добавлялись именно
	// в тот чат, который создаётся текущей операцией.
	query = `
		INSERT INTO chat_members (
			chat_id,
			user_id
		)
		VALUES ($1, $2);
	`

	for _, member := range members {
		_, err = tx.Exec(
			ctx,
			query,
			chat.ID,
			member.UserID,
		)
		if err != nil {
			// Один и тот же пользователь уже состоит в этом чате.
			if errors.Is(err, postgres_pool.ErrAlreadyExists) {
				return core_model.Chat{}, core_errors.ErrAlreadyExists
			}

			return core_model.Chat{}, fmt.Errorf(
				"create chat member: %w",
				err,
			)
		}
	}

	// Все операции прошли успешно —
	// фиксируем изменения транзакции.
	if err := tx.Commit(ctx); err != nil {
		return core_model.Chat{}, fmt.Errorf(
			"commit transaction: %w",
			err,
		)
	}

	return repository_mapper.ChatToCore(chatModel), nil
}

// GetChat возвращает чат по его ID.
func (r *Repository) GetChat(
	ctx context.Context,
	chatID uuid.UUID,
) (core_model.Chat, error) {

	// Ограничиваем время выполнения запроса.
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	query := `
		SELECT id, type, created_at
		FROM chats
		WHERE id = $1;
	`

	row := r.pool.QueryRow(
		ctx,
		query,
		chatID,
	)

	var chatModel repository_model.Chat

	err := row.Scan(
		&chatModel.ID,
		&chatModel.Type,
		&chatModel.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, postgres_pool.ErrNoRows) {
			return core_model.Chat{}, core_errors.ErrNotFound
		}

		return core_model.Chat{}, fmt.Errorf("get chat: %w", err)
	}

	return repository_mapper.ChatToCore(chatModel), nil
}

// GetUserChats возвращает все чаты пользователя.
//
// Чаты сортируются по времени последнего сообщения.
// Если сообщений ещё нет — используется время создания чата.
func (r *Repository) GetUserChats(
	ctx context.Context,
	userID uuid.UUID,
) ([]core_model.Chat, error) {

	// Ограничиваем время выполнения запроса.
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	query := `
		SELECT
 		  chats.id,
  		  chats.type,
  		  chats.created_at
		FROM chat_members
		JOIN chats ON chat_members.chat_id = chats.id
		LEFT JOIN messages ON messages.chat_id = chats.id
		WHERE chat_members.user_id = $1
		GROUP BY chats.id, chats.type, chats.created_at
		ORDER BY COALESCE(MAX(messages.created_at), chats.created_at) DESC;
	`

	rows, err := r.pool.Query(
		ctx,
		query,
		userID,
	)
	if err != nil {
		return []core_model.Chat{}, fmt.Errorf(
			"get user chats: %w",
			err,
		)
	}
	defer rows.Close()

	var chatModels []repository_model.Chat

	for rows.Next() {
		var chatModel repository_model.Chat

		err := rows.Scan(
			&chatModel.ID,
			&chatModel.Type,
			&chatModel.CreatedAt,
		)
		if err != nil {
			return []core_model.Chat{}, fmt.Errorf(
				"scan user chat: %w",
				err,
			)
		}

		chatModels = append(
			chatModels,
			chatModel,
		)
	}

	if err := rows.Err(); err != nil {
		return []core_model.Chat{}, fmt.Errorf(
			"get user chats rows: %w",
			err,
		)
	}

	return repository_mapper.ChatsToCore(chatModels), nil
}

// IsChatMember проверяет, состоит ли пользователь в указанном чате.
func (r *Repository) IsChatMember(
	ctx context.Context,
	chatID uuid.UUID,
	userID uuid.UUID,
) (bool, error) {

	// Ограничиваем время выполнения запроса.
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	query := `
		SELECT EXISTS (
			SELECT 1
			FROM chat_members
			WHERE chat_id = $1
				AND user_id = $2
		);
	`

	row := r.pool.QueryRow(
		ctx,
		query,
		chatID,
		userID,
	)

	var exists bool

	if err := row.Scan(&exists); err != nil {
		return false, fmt.Errorf(
			"check chat member: %w",
			err,
		)
	}

	return exists, nil
}

// DeleteChat удаляет чат по ID.
//
// Благодаря ON DELETE CASCADE PostgreSQL автоматически удалит
// связанные записи из chat_members и messages.
func (r *Repository) DeleteChat(
	ctx context.Context,
	chatID uuid.UUID,
) error {

	// Ограничиваем время выполнения запроса.
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	query := `
		DELETE FROM chats
		WHERE id = $1;
	`

	tag, err := r.pool.Exec(
		ctx,
		query,
		chatID,
	)
	if err != nil {
		return fmt.Errorf(
			"delete chat: %w",
			err,
		)
	}

	// DELETE без совпадений не считается ошибкой PostgreSQL,
	// поэтому отдельно проверяем, была ли удалена запись.
	if tag.RowsAffected() == 0 {
		return core_errors.ErrNotFound
	}

	return nil
}

// GetDirectChatBetweenUsers возвращает direct-чат,
// в котором состоят оба указанных пользователя.
func (r *Repository) GetDirectChatBetweenUsers(
	ctx context.Context,
	creatorID uuid.UUID,
	targetID uuid.UUID,
) (core_model.Chat, error) {

	// Ограничиваем время выполнения запроса к БД.
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	// Ищем direct-чат, в котором одновременно состоят
	// creatorID и targetID.
	//
	// Используем два JOIN к chat_members:
	// первый проверяет наличие creatorID,
	// второй — наличие targetID в том же чате.
	query := `
		SELECT
			chats.id,
			chats.type,
			chats.created_at
		FROM chats
		JOIN chat_members AS first_member
			ON first_member.chat_id = chats.id
		JOIN chat_members AS second_member
			ON second_member.chat_id = chats.id
		WHERE chats.type = 'direct'
			AND first_member.user_id = $1
			AND second_member.user_id = $2
		LIMIT 1;
	`

	row := r.pool.QueryRow(
		ctx,
		query,
		creatorID,
		targetID,
	)

	var chatModel repository_model.Chat

	err := row.Scan(
		&chatModel.ID,
		&chatModel.Type,
		&chatModel.CreatedAt,
	)
	if err != nil {
		// Если такого direct-чата нет,
		// преобразуем ошибку repository-слоя в core ErrNotFound.
		if errors.Is(err, postgres_pool.ErrNoRows) {
			return core_model.Chat{}, core_errors.ErrNotFound
		}

		return core_model.Chat{}, fmt.Errorf(
			"get direct chat between users: %w",
			err,
		)
	}

	return repository_mapper.ChatToCore(chatModel), nil
}
