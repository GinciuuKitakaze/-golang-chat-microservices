package service

import (
	"context"
	"uuid"

	core_logger "github.com/GinciuuKitakaze/gateway/internal/core/logger"
	core_model "github.com/GinciuuKitakaze/gateway/internal/core/model"
)

// GatewayService — основной сервис Gateway.
// Оркестрирует вызовы между Users Service, Auth Service и Chat Service.
type GatewayService struct {
	logger *core_logger.Logger

	usersService UsersService
	authService  AuthService
	chatService  ChatService
}

// NewGatewayService — создаёт GatewayService со всеми зависимостями.
func NewGatewayService(
	logger *core_logger.Logger,
	usersService UsersService,
	authService AuthService,
	chatService ChatService,
) *GatewayService {
	return &GatewayService{
		logger:       logger,
		usersService: usersService,
		authService:  authService,
		chatService:  chatService,
	}
}

// UsersService — интерфейс клиента Users Service.
// Gateway зависит от интерфейса, а не от конкретной реализации gRPC-клиента.
type UsersService interface {
	CreateUser(
		ctx context.Context,
		req core_model.User,
	) (core_model.User, error)

	GetUser(
		ctx context.Context,
		userID uuid.UUID,
	) (core_model.User, error)

	GetUsers(
		ctx context.Context,
		limit,
		offset uint32,
	) ([]core_model.User, error)

	GetUserByEmailOrPhone(
		ctx context.Context,
		emailOrPhone string,
	) (core_model.User, error)

	DeleteUser(
		ctx context.Context,
		userID uuid.UUID,
	) (core_model.User, error)

	UpdateUser(
		ctx context.Context,
		updatedUser core_model.UpdateUser,
	) (core_model.User, error)
}

// AuthService — интерфейс клиента Auth Service.
// Через него Gateway работает с регистрацией, логином и токенами.
type AuthService interface {
	Register(
		ctx context.Context,
		req core_model.AuthRegister,
	) error

	Login(
		ctx context.Context,
		req core_model.AuthLogin,
	) (core_model.TokenPair, error)

	Refresh(
		ctx context.Context,
		refreshToken string,
	) (core_model.TokenPair, error)

	Validate(
		ctx context.Context,
		accessToken string,
	) (uuid.UUID, error)

	Logout(
		ctx context.Context,
		req core_model.AuthLogout,
	) error

	DeleteUserAuthData(
		ctx context.Context,
		userID uuid.UUID,
	) error
}

// ChatService — интерфейс клиента Chat Service.
// Через него Gateway работает с чатами и сообщениями.
type ChatService interface {
	CreateChat(
		ctx context.Context,
		req core_model.CreateChat,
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

	CreateMessage(
		ctx context.Context,
		req core_model.Message,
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
