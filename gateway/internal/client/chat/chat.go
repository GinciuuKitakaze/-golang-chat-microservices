package chat

import (
	"context"
	"fmt"
	"uuid"

	core_model "github.com/GinciuuKitakaze/gateway/internal/core/model"
	chatpb "github.com/GinciuuKitakaze/messenger-contracts/chat/go"
)

type Service struct {
	client chatpb.ChatServiceClient
}

func NewService(
	client chatpb.ChatServiceClient,
) *Service {
	return &Service{
		client: client,
	}
}

// CreateChat создаёт direct-чат через Chat Service.
func (s *Service) CreateChat(
	ctx context.Context,
	req core_model.CreateChat,
) (core_model.Chat, error) {
	res, err := s.client.CreateChat(
		ctx,
		&chatpb.CreateChatRequest{
			Chat: &chatpb.CreateChat{
				CreatorId: req.CreatorID.String(),
				TargetId:  req.TargetID.String(),
			},
		},
	)
	if err != nil {
		return core_model.Chat{}, err
	}

	chatID, err := uuid.Parse(res.GetChat().GetChatId())
	if err != nil {
		return core_model.Chat{}, fmt.Errorf(
			"parse chat id: %w",
			err,
		)
	}

	return core_model.Chat{
		ID:        chatID,
		Type:      res.GetChat().GetType(),
		CreatedAt: res.GetChat().GetCreatedAt().AsTime(),
	}, nil
}

// GetChat возвращает чат через Chat Service.
func (s *Service) GetChat(
	ctx context.Context,
	chatID uuid.UUID,
	userID uuid.UUID,
) (core_model.Chat, error) {
	res, err := s.client.GetChat(
		ctx,
		&chatpb.GetChatRequest{
			ChatId: chatID.String(),
			UserId: userID.String(),
		},
	)
	if err != nil {
		return core_model.Chat{}, err
	}

	responseChatID, err := uuid.Parse(
		res.GetChat().GetChatId(),
	)
	if err != nil {
		return core_model.Chat{}, fmt.Errorf(
			"parse chat id: %w",
			err,
		)
	}

	return core_model.Chat{
		ID:        responseChatID,
		Type:      res.GetChat().GetType(),
		CreatedAt: res.GetChat().GetCreatedAt().AsTime(),
	}, nil
}

// GetUserChats возвращает список чатов пользователя.
func (s *Service) GetUserChats(
	ctx context.Context,
	userID uuid.UUID,
) ([]core_model.Chat, error) {
	res, err := s.client.GetUserChats(
		ctx,
		&chatpb.GetUserChatsRequest{
			UserId: userID.String(),
		},
	)
	if err != nil {
		return []core_model.Chat{}, err
	}

	chats := make([]core_model.Chat, len(res.GetChats()))

	for i, chat := range res.GetChats() {
		chatID, err := uuid.Parse(chat.GetChatId())
		if err != nil {
			return []core_model.Chat{}, fmt.Errorf(
				"parse chat id: %w",
				err,
			)
		}

		chats[i] = core_model.Chat{
			ID:        chatID,
			Type:      chat.GetType(),
			CreatedAt: chat.GetCreatedAt().AsTime(),
		}
	}

	return chats, nil
}

// DeleteChat удаляет чат через Chat Service.
func (s *Service) DeleteChat(
	ctx context.Context,
	chatID uuid.UUID,
	userID uuid.UUID,
) error {
	_, err := s.client.DeleteChat(
		ctx,
		&chatpb.DeleteChatRequest{
			ChatId: chatID.String(),
			UserId: userID.String(),
		},
	)
	if err != nil {
		return err
	}

	return nil
}

// CreateMessage создаёт сообщение через Chat Service.
func (s *Service) CreateMessage(
	ctx context.Context,
	req core_model.Message,
) (core_model.Message, error) {
	res, err := s.client.CreateMessage(
		ctx,
		&chatpb.CreateMessageRequest{
			Message: &chatpb.CreateMessage{
				ChatId:   req.ChatID.String(),
				SenderId: req.SenderID.String(),
				Text:     req.Text,
			},
		},
	)
	if err != nil {
		return core_model.Message{}, err
	}

	messageID, err := uuid.Parse(
		res.GetMessage().GetMessageId(),
	)
	if err != nil {
		return core_model.Message{}, fmt.Errorf(
			"parse message id: %w",
			err,
		)
	}

	chatID, err := uuid.Parse(
		res.GetMessage().GetChatId(),
	)
	if err != nil {
		return core_model.Message{}, fmt.Errorf(
			"parse chat id: %w",
			err,
		)
	}

	senderID, err := uuid.Parse(
		res.GetMessage().GetSenderId(),
	)
	if err != nil {
		return core_model.Message{}, fmt.Errorf(
			"parse sender id: %w",
			err,
		)
	}

	return core_model.Message{
		ID:        messageID,
		ChatID:    chatID,
		SenderID:  senderID,
		Text:      res.GetMessage().GetText(),
		CreatedAt: res.GetMessage().GetCreatedAt().AsTime(),
	}, nil
}

// GetMessages возвращает историю сообщений чата.
func (s *Service) GetMessages(
	ctx context.Context,
	chatID uuid.UUID,
	userID uuid.UUID,
	limit uint64,
	offset uint64,
) ([]core_model.Message, error) {
	res, err := s.client.GetMessages(
		ctx,
		&chatpb.GetMessagesRequest{
			ChatId: chatID.String(),
			UserId: userID.String(),
			Limit:  limit,
			Offset: offset,
		},
	)
	if err != nil {
		return []core_model.Message{}, err
	}

	messages := make(
		[]core_model.Message,
		len(res.GetMessages()),
	)

	for i, message := range res.GetMessages() {
		messageID, err := uuid.Parse(
			message.GetMessageId(),
		)
		if err != nil {
			return []core_model.Message{}, fmt.Errorf(
				"parse message id: %w",
				err,
			)
		}

		messageChatID, err := uuid.Parse(
			message.GetChatId(),
		)
		if err != nil {
			return []core_model.Message{}, fmt.Errorf(
				"parse chat id: %w",
				err,
			)
		}

		senderID, err := uuid.Parse(
			message.GetSenderId(),
		)
		if err != nil {
			return []core_model.Message{}, fmt.Errorf(
				"parse sender id: %w",
				err,
			)
		}

		messages[i] = core_model.Message{
			ID:        messageID,
			ChatID:    messageChatID,
			SenderID:  senderID,
			Text:      message.GetText(),
			CreatedAt: message.GetCreatedAt().AsTime(),
		}
	}

	return messages, nil
}

// DeleteMessage удаляет сообщение через Chat Service.
func (s *Service) DeleteMessage(
	ctx context.Context,
	messageID uuid.UUID,
	userID uuid.UUID,
) error {
	_, err := s.client.DeleteMessage(
		ctx,
		&chatpb.DeleteMessageRequest{
			MessageId: messageID.String(),
			UserId:    userID.String(),
		},
	)
	if err != nil {
		return err
	}

	return nil
}
