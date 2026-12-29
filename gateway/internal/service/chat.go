package service

import (
	"context"
	"fmt"
	"uuid"

	core_model "github.com/GinciuuKitakaze/gateway/internal/core/model"
)

// CreateChat создаёт новый чат через Chat Service.
func (s *GatewayService) CreateChat(
	ctx context.Context,
	req core_model.CreateChat,
) (core_model.Chat, error) {
	chat, err := s.chatService.CreateChat(
		ctx,
		req,
	)
	if err != nil {
		return core_model.Chat{}, fmt.Errorf(
			"create chat: %w",
			err,
		)
	}

	return chat, nil
}

// GetChat возвращает чат по ID через Chat Service.
func (s *GatewayService) GetChat(
	ctx context.Context,
	chatID uuid.UUID,
	userID uuid.UUID,
) (core_model.Chat, error) {
	chat, err := s.chatService.GetChat(
		ctx,
		chatID,
		userID,
	)
	if err != nil {
		return core_model.Chat{}, fmt.Errorf(
			"get chat: %w",
			err,
		)
	}

	return chat, nil
}

// GetUserChats возвращает список чатов пользователя.
func (s *GatewayService) GetUserChats(
	ctx context.Context,
	userID uuid.UUID,
) ([]core_model.Chat, error) {
	chats, err := s.chatService.GetUserChats(
		ctx,
		userID,
	)
	if err != nil {
		return []core_model.Chat{}, fmt.Errorf(
			"get user chats: %w",
			err,
		)
	}

	return chats, nil
}

// DeleteChat удаляет чат через Chat Service.
func (s *GatewayService) DeleteChat(
	ctx context.Context,
	chatID uuid.UUID,
	userID uuid.UUID,
) error {
	if err := s.chatService.DeleteChat(
		ctx,
		chatID,
		userID,
	); err != nil {
		return fmt.Errorf(
			"delete chat: %w",
			err,
		)
	}

	return nil
}
