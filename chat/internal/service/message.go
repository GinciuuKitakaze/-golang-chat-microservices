package service

import (
	"context"
	"fmt"
	"strings"
	"uuid"

	core_errors "github.com/GinciuuKitakaze/chat/internal/core/errors"
	core_model "github.com/GinciuuKitakaze/chat/internal/core/model"
)

// CreateMessage создаёт новое сообщение в чате.
//
// Service отвечает за бизнес-проверки:
//   - сообщение не должно быть пустым;
//   - отправитель должен состоять в чате.
//
// После проверок service формирует core-модель сообщения
// и передаёт её в repository для сохранения.
func (s *ChatService) CreateMessage(
	ctx context.Context,
	input core_model.CreateMessage,
) (core_model.Message, error) {

	// Нельзя отправлять пустые сообщения
	// или сообщения, состоящие только из пробелов.
	if strings.TrimSpace(input.Text) == "" {
		return core_model.Message{}, core_errors.ErrValidation
	}

	// Проверяем, что отправитель состоит в чате.
	isChatMember, err := s.repo.IsChatMember(
		ctx,
		input.ChatID,
		input.SenderID,
	)
	if err != nil {
		return core_model.Message{}, fmt.Errorf(
			"check chat member: %w",
			err,
		)
	}

	// Пользователь не состоит в чате — отправка запрещена.
	if !isChatMember {
		return core_model.Message{}, core_errors.ErrForbidden
	}

	// Формируем сообщение на уровне service.
	// ID генерируется здесь, repository только сохраняет готовую сущность.
	message := core_model.Message{
		ID:       uuid.NewV7(),
		ChatID:   input.ChatID,
		SenderID: input.SenderID,
		Text:     input.Text,
	}

	// Сохраняем сообщение через repository.
	createdMessage, err := s.repo.CreateMessage(
		ctx,
		message,
	)
	if err != nil {
		return core_model.Message{}, fmt.Errorf(
			"create message: %w",
			err,
		)
	}

	return createdMessage, nil
}

// GetMessages возвращает историю сообщений указанного чата.
//
// Читать сообщения может только пользователь,
// который является участником этого чата.
func (s *ChatService) GetMessages(
	ctx context.Context,
	chatID uuid.UUID,
	userID uuid.UUID,
	limit uint64,
	offset uint64,
) ([]core_model.Message, error) {

	// Проверяем, имеет ли пользователь доступ к чату.
	isChatMember, err := s.repo.IsChatMember(
		ctx,
		chatID,
		userID,
	)
	if err != nil {
		return []core_model.Message{}, fmt.Errorf(
			"check chat member: %w",
			err,
		)
	}

	// Пользователь не состоит в чате — доступ запрещён.
	if !isChatMember {
		return []core_model.Message{}, core_errors.ErrForbidden
	}

	// После проверки доступа получаем историю сообщений чата.
	messages, err := s.repo.GetMessages(
		ctx,
		chatID,
		limit,
		offset,
	)
	if err != nil {
		return []core_model.Message{}, fmt.Errorf(
			"get messages: %w",
			err,
		)
	}

	return messages, nil
}

// DeleteMessage удаляет сообщение по ID.
//
// Удалять сообщение может только его автор.
// Для проверки сначала получаем сообщение из repository,
// затем сравниваем senderID с текущим userID.
func (s *ChatService) DeleteMessage(
	ctx context.Context,
	messageID uuid.UUID,
	userID uuid.UUID,
) error {

	// Получаем сообщение, чтобы проверить его автора.
	message, err := s.repo.GetMessage(
		ctx,
		messageID,
	)
	if err != nil {
		return fmt.Errorf(
			"get message: %w",
			err,
		)
	}

	// Удалять сообщение может только его автор.
	if message.SenderID != userID {
		return core_errors.ErrForbidden
	}

	// Удаляем сообщение после успешной проверки прав.
	if err := s.repo.DeleteMessage(
		ctx,
		messageID,
	); err != nil {
		return fmt.Errorf(
			"delete message: %w",
			err,
		)
	}

	return nil
}
