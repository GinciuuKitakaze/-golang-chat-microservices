package service

import (
	"context"
	"uuid"

	core_logger "github.com/GinciuuKitakaze/chat/internal/core/logger"
	core_model "github.com/GinciuuKitakaze/chat/internal/core/model"
)

type ChatService struct {
	repo   Repository
	logger *core_logger.Logger
}

func NewChatService(
	repo Repository,
	logger *core_logger.Logger,
) *ChatService {
	return &ChatService{
		repo:   repo,
		logger: logger,
	}
}

type Repository interface {
	CreateChat(
		ctx context.Context,
		chat core_model.Chat,
		members []core_model.ChatMember,
	) (core_model.Chat, error)

	GetChat(
		ctx context.Context,
		chatID uuid.UUID,
	) (core_model.Chat, error)

	GetUserChats(
		ctx context.Context,
		userID uuid.UUID,
	) ([]core_model.Chat, error)

	IsChatMember(
		ctx context.Context,
		chatID,
		userID uuid.UUID,
	) (bool, error)

	DeleteChat(
		ctx context.Context,
		chatID uuid.UUID,
	) error

	GetDirectChatBetweenUsers(
		ctx context.Context,
		creatorID uuid.UUID,
		targetID uuid.UUID,
	) (core_model.Chat, error)

	CreateMessage(
		ctx context.Context,
		message core_model.Message,
	) (core_model.Message, error)

	GetMessage(
		ctx context.Context,
		messageID uuid.UUID,
	) (core_model.Message, error)

	GetMessages(
		ctx context.Context,
		chatID uuid.UUID,
		limit uint64,
		offset uint64,
	) ([]core_model.Message, error)

	DeleteMessage(
		ctx context.Context,
		messageID uuid.UUID,
	) error
}
