package grpctransport

import (
	"context"
	"uuid"

	core_model "github.com/GinciuuKitakaze/chat/internal/core/model"
	transport_mapper "github.com/GinciuuKitakaze/chat/internal/transport/mapper"
	chatpb "github.com/GinciuuKitakaze/messenger-contracts/chat/go"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
)

// CreateChat создаёт direct-чат между двумя пользователями.
func (s *Server) CreateChat(
	ctx context.Context,
	req *chatpb.CreateChatRequest,
) (*chatpb.CreateChatResponse, error) {

	// Проверяем и преобразуем creator_id из строки protobuf в UUID.
	creatorID, err := uuid.Parse(
		req.GetChat().GetCreatorId(),
	)
	if err != nil {
		return nil, status.Error(
			codes.InvalidArgument,
			"invalid creator_id",
		)
	}

	// Проверяем и преобразуем target_id.
	targetID, err := uuid.Parse(
		req.GetChat().GetTargetId(),
	)
	if err != nil {
		return nil, status.Error(
			codes.InvalidArgument,
			"invalid target_id",
		)
	}

	input := core_model.CreateChat{
		CreatorID: creatorID,
		TargetID:  targetID,
	}

	// Передаём бизнес-операцию в service-слой.
	chat, err := s.chatService.CreateChat(
		ctx,
		input,
	)
	if err != nil {
		return nil, toGRPCError(err)
	}

	// Преобразуем core-модель в protobuf response.
	return &chatpb.CreateChatResponse{
		Chat: transport_mapper.ChatToProto(chat),
	}, nil
}

// GetChat возвращает чат, если пользователь имеет к нему доступ.
func (s *Server) GetChat(
	ctx context.Context,
	req *chatpb.GetChatRequest,
) (*chatpb.GetChatResponse, error) {

	// Проверяем chat_id.
	chatID, err := uuid.Parse(
		req.GetChatId(),
	)
	if err != nil {
		return nil, status.Error(
			codes.InvalidArgument,
			"invalid chat_id",
		)
	}

	// Проверяем user_id.
	userID, err := uuid.Parse(
		req.GetUserId(),
	)
	if err != nil {
		return nil, status.Error(
			codes.InvalidArgument,
			"invalid user_id",
		)
	}

	chat, err := s.chatService.GetChat(
		ctx,
		chatID,
		userID,
	)
	if err != nil {
		return nil, toGRPCError(err)
	}

	return &chatpb.GetChatResponse{
		Chat: transport_mapper.ChatToProto(chat),
	}, nil
}

// GetUserChats возвращает все чаты пользователя.
func (s *Server) GetUserChats(
	ctx context.Context,
	req *chatpb.GetUserChatsRequest,
) (*chatpb.GetUserChatsResponse, error) {

	// Проверяем user_id.
	userID, err := uuid.Parse(
		req.GetUserId(),
	)
	if err != nil {
		return nil, status.Error(
			codes.InvalidArgument,
			"invalid user_id",
		)
	}

	chats, err := s.chatService.GetUserChats(
		ctx,
		userID,
	)
	if err != nil {
		return nil, toGRPCError(err)
	}

	return &chatpb.GetUserChatsResponse{
		Chats: transport_mapper.ChatsToProto(chats),
	}, nil
}

// DeleteChat удаляет чат, если пользователь имеет к нему доступ.
func (s *Server) DeleteChat(
	ctx context.Context,
	req *chatpb.DeleteChatRequest,
) (*emptypb.Empty, error) {

	// Проверяем chat_id.
	chatID, err := uuid.Parse(
		req.GetChatId(),
	)
	if err != nil {
		return nil, status.Error(
			codes.InvalidArgument,
			"invalid chat_id",
		)
	}

	// Проверяем user_id.
	userID, err := uuid.Parse(
		req.GetUserId(),
	)
	if err != nil {
		return nil, status.Error(
			codes.InvalidArgument,
			"invalid user_id",
		)
	}

	if err := s.chatService.DeleteChat(
		ctx,
		chatID,
		userID,
	); err != nil {
		return nil, toGRPCError(err)
	}

	return &emptypb.Empty{}, nil
}
