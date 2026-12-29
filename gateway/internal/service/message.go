package service

import (
	"context"
	"fmt"
	"uuid"

	core_model "github.com/GinciuuKitakaze/gateway/internal/core/model"
)

// CreateMessage создаёт новое сообщение через Chat Service.
func (s *GatewayService) CreateMessage(
	ctx context.Context,
	req core_model.Message,
) (core_model.Message, error) {
	message, err := s.chatService.CreateMessage(
		ctx,
		req,
	)
	if err != nil {
		return core_model.Message{}, fmt.Errorf(
			"create message: %w",
			err,
		)
	}

	return message, nil
}

// GetMessages возвращает историю сообщений чата.
func (s *GatewayService) GetMessages(
	ctx context.Context,
	chatID uuid.UUID,
	userID uuid.UUID,
	limit uint64,
	offset uint64,
) ([]core_model.Message, error) {
	messages, err := s.chatService.GetMessages(
		ctx,
		chatID,
		userID,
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

// DeleteMessage удаляет сообщение через Chat Service.
func (s *GatewayService) DeleteMessage(
	ctx context.Context,
	messageID uuid.UUID,
	userID uuid.UUID,
) error {
	if err := s.chatService.DeleteMessage(
		ctx,
		messageID,
		userID,
	); err != nil {
		return fmt.Errorf(
			"delete message: %w",
			err,
		)
	}

	return nil
}
