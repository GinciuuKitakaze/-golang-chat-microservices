package grpctransport

import (
	"context"
	"uuid"

	core_logger "github.com/GinciuuKitakaze/chat/internal/core/logger"
	core_model "github.com/GinciuuKitakaze/chat/internal/core/model"
	chatpb "github.com/GinciuuKitakaze/messenger-contracts/chat/go"
)

// Server реализует gRPC ChatServiceServer.
//
// Transport-слой отвечает за:
//   - преобразование protobuf-запросов в core-модели
//   - базовую валидацию транспортных данных
//   - вызов service-слоя
//   - преобразование core-моделей обратно в protobuf
//   - преобразование core-ошибок в gRPC status errors
type Server struct {
	chatpb.UnimplementedChatServiceServer

	chatService ChatService
	logger      *core_logger.Logger
}

// NewServer создаёт новый gRPC Server.
func NewServer(
	chatService ChatService,
	logger *core_logger.Logger,
) *Server {
	return &Server{
		chatService: chatService,
		logger:      logger,
	}
}

// ChatService описывает методы service-слоя,
// которые необходимы gRPC transport.
type ChatService interface {
	// Chats.
	CreateChat(
		ctx context.Context,
		input core_model.CreateChat,
	) (core_model.Chat, error)

	GetChat(
		ctx context.Context,
		chatID uuid.UUID,
		userID uuid.UUID,
	) (core_model.Chat, error)

	GetUserChats(
		ctx context.Context,
		userID uuid.UUID,
	) ([]core_model.Chat, error)

	DeleteChat(
		ctx context.Context,
		chatID uuid.UUID,
		userID uuid.UUID,
	) error

	// Messages.
	CreateMessage(
		ctx context.Context,
		input core_model.CreateMessage,
	) (core_model.Message, error)

	GetMessages(
		ctx context.Context,
		chatID uuid.UUID,
		userID uuid.UUID,
		limit uint64,
		offset uint64,
	) ([]core_model.Message, error)

	DeleteMessage(
		ctx context.Context,
		messageID uuid.UUID,
		userID uuid.UUID,
	) error
}
