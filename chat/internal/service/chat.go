package service

import (
	"context"
	"errors"
	"fmt"
	"uuid"

	core_errors "github.com/GinciuuKitakaze/chat/internal/core/errors"
	core_model "github.com/GinciuuKitakaze/chat/internal/core/model"
)

// CreateChat создаёт новый direct-чат между двумя пользователями.
//
// Если direct-чат между пользователями уже существует,
// возвращает существующий чат без создания дубликата.
func (s *ChatService) CreateChat(
	ctx context.Context,
	input core_model.CreateChat,
) (core_model.Chat, error) {

	// Нельзя создать direct-чат пользователя с самим собой.
	if input.CreatorID == input.TargetID {
		return core_model.Chat{}, core_errors.ErrValidation
	}

	// Проверяем, существует ли уже direct-чат
	// между этими пользователями.
	existingChat, err := s.repo.GetDirectChatBetweenUsers(
		ctx,
		input.CreatorID,
		input.TargetID,
	)
	if err == nil {
		return existingChat, nil
	}

	// ErrNotFound означает, что чата ещё нет —
	// это нормальный сценарий для создания нового чата.
	if !errors.Is(err, core_errors.ErrNotFound) {
		return core_model.Chat{}, err
	}

	// Генерируем ID нового чата на уровне service.
	chatID := uuid.NewV7()

	chat := core_model.Chat{
		ID:   chatID,
		Type: core_model.ChatTypeDirect,
	}

	// Формируем двух участников direct-чата:
	// создателя и выбранного пользователя.
	members := []core_model.ChatMember{
		{
			ChatID: chatID,
			UserID: input.CreatorID,
		},
		{
			ChatID: chatID,
			UserID: input.TargetID,
		},
	}

	// Repository только сохраняет уже сформированные сущности.
	createdChat, err := s.repo.CreateChat(
		ctx,
		chat,
		members,
	)
	if err != nil {
		return core_model.Chat{}, err
	}

	return createdChat, nil
}

// GetChat возвращает чат по ID.
//
// Доступ к чату получает только пользователь,
// который является его участником.
func (s *ChatService) GetChat(
	ctx context.Context,
	chatID uuid.UUID,
	userID uuid.UUID,
) (core_model.Chat, error) {

	// Проверяем, имеет ли пользователь доступ к чату.
	isChatMember, err := s.repo.IsChatMember(ctx, chatID, userID)
	if err != nil {
		return core_model.Chat{}, fmt.Errorf(
			"check chat member: %w",
			err,
		)
	}

	// Пользователь не состоит в чате — доступ запрещён.
	if !isChatMember {
		return core_model.Chat{}, core_errors.ErrForbidden
	}

	// После проверки доступа получаем сам чат.
	chat, err := s.repo.GetChat(ctx, chatID)
	if err != nil {
		return core_model.Chat{}, fmt.Errorf(
			"get chat: %w",
			err,
		)
	}

	return chat, nil
}

// GetUserChats возвращает список чатов пользователя.
//
// Repository возвращает только те чаты,
// в которых пользователь является участником.
func (s *ChatService) GetUserChats(
	ctx context.Context,
	userID uuid.UUID,
) ([]core_model.Chat, error) {
	// Получаем все чаты пользователя.
	chats, err := s.repo.GetUserChats(ctx, userID)
	if err != nil {
		return []core_model.Chat{}, fmt.Errorf(
			"get user chats: %w",
			err,
		)
	}

	return chats, nil
}

// DeleteChat удаляет чат по ID.
//
// Удалить чат может только пользователь,
// который является его участником.
// Связанные участники и сообщения удаляются
// на уровне PostgreSQL через ON DELETE CASCADE.
func (s *ChatService) DeleteChat(
	ctx context.Context,
	chatID uuid.UUID,
	userID uuid.UUID,
) error {
	// Проверяем, имеет ли пользователь доступ к чату.
	isChatMember, err := s.repo.IsChatMember(ctx, chatID, userID)
	if err != nil {
		return fmt.Errorf(
			"check chat member: %w",
			err,
		)
	}

	// Пользователь не состоит в чате — доступ запрещён.
	if !isChatMember {
		return core_errors.ErrForbidden
	}

	// Удаляем чат.
	// Связанные участники и сообщения удалятся через ON DELETE CASCADE.
	if err := s.repo.DeleteChat(ctx, chatID); err != nil {
		return fmt.Errorf(
			"delete chat: %w",
			err,
		)
	}

	return nil
}
