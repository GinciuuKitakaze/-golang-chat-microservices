package transport_mapper

import (
	core_model "github.com/GinciuuKitakaze/chat/internal/core/model"
	chatpb "github.com/GinciuuKitakaze/messenger-contracts/chat/go"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// ChatToProto преобразует core-модель чата в protobuf-модель.
func ChatToProto(chat core_model.Chat) *chatpb.Chat {
	return &chatpb.Chat{
		ChatId:    chat.ID.String(),
		Type:      string(chat.Type),
		CreatedAt: timestamppb.New(chat.CreatedAt),
	}
}

// ChatsToProto преобразует список core-моделей чатов
// в список protobuf-моделей.
func ChatsToProto(chats []core_model.Chat) []*chatpb.Chat {
	result := make([]*chatpb.Chat, len(chats))

	for i, chat := range chats {
		result[i] = ChatToProto(chat)
	}

	return result
}

// MessageToProto преобразует core-модель сообщения в protobuf-модель.
func MessageToProto(message core_model.Message) *chatpb.Message {
	return &chatpb.Message{
		MessageId: message.ID.String(),
		ChatId:    message.ChatID.String(),
		SenderId:  message.SenderID.String(),
		Text:      message.Text,
		CreatedAt: timestamppb.New(message.CreatedAt),
	}
}

// MessagesToProto преобразует список core-моделей сообщений
// в список protobuf-моделей.
func MessagesToProto(messages []core_model.Message) []*chatpb.Message {
	result := make([]*chatpb.Message, len(messages))

	for i, message := range messages {
		result[i] = MessageToProto(message)
	}

	return result
}
