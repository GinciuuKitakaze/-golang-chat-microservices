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

func (s *Server) CreateMessage(
	ctx context.Context,
	req *chatpb.CreateMessageRequest,
) (*chatpb.CreateMessageResponse, error) {

	// Проверяем и преобразуем chat_id из protobuf в UUID.
	chatID, err := uuid.Parse(
		req.GetMessage().GetChatId(),
	)
	if err != nil {
		return nil, status.Error(
			codes.InvalidArgument,
			"invalid chat_id",
		)
	}

	// Проверяем и преобразуем sender_id из protobuf в UUID.
	senderID, err := uuid.Parse(
		req.GetMessage().GetSenderId(),
	)
	if err != nil {
		return nil, status.Error(
			codes.InvalidArgument,
			"invalid sender_id",
		)
	}

	input := core_model.CreateMessage{
		ChatID:   chatID,
		SenderID: senderID,
		Text:     req.GetMessage().GetText(),
	}

	message, err := s.chatService.CreateMessage(
		ctx,
		input,
	)
	if err != nil {
		return nil, toGRPCError(err)
	}

	return &chatpb.CreateMessageResponse{
		Message: transport_mapper.MessageToProto(message),
	}, nil
}

func (s *Server) GetMessages(
	ctx context.Context,
	req *chatpb.GetMessagesRequest,
) (*chatpb.GetMessagesResponse, error) {

	// Проверяем и преобразуем chat_id из protobuf в UUID.
	chatID, err := uuid.Parse(
		req.GetChatId(),
	)
	if err != nil {
		return nil, status.Error(
			codes.InvalidArgument,
			"invalid chat_id",
		)
	}

	// Проверяем и преобразуем user_id из protobuf в UUID.
	userID, err := uuid.Parse(
		req.GetUserId(),
	)
	if err != nil {
		return nil, status.Error(
			codes.InvalidArgument,
			"invalid user_id",
		)
	}

	messages, err := s.chatService.GetMessages(
		ctx,
		chatID,
		userID,
		req.GetLimit(),
		req.GetOffset(),
	)
	if err != nil {
		return nil, toGRPCError(err)
	}

	return &chatpb.GetMessagesResponse{
		Messages: transport_mapper.MessagesToProto(messages),
	}, nil
}

func (s *Server) DeleteMessage(
	ctx context.Context,
	req *chatpb.DeleteMessageRequest,
) (*emptypb.Empty, error) {

	// Проверяем и преобразуем message_id из protobuf в UUID.
	messageID, err := uuid.Parse(
		req.GetMessageId(),
	)
	if err != nil {
		return nil, status.Error(
			codes.InvalidArgument,
			"invalid message_id",
		)
	}

	// Проверяем и преобразуем user_id из protobuf в UUID.
	userID, err := uuid.Parse(
		req.GetUserId(),
	)
	if err != nil {
		return nil, status.Error(
			codes.InvalidArgument,
			"invalid user_id",
		)
	}

	if err := s.chatService.DeleteMessage(
		ctx,
		messageID,
		userID,
	); err != nil {
		return nil, toGRPCError(err)
	}

	return &emptypb.Empty{}, nil
}
