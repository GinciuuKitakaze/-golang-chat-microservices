package repository_mapper

import (
	core_model "github.com/GinciuuKitakaze/chat/internal/core/model"
	repository_model "github.com/GinciuuKitakaze/chat/internal/repository/model"
)

// ChatToCore преобразует repository-модель чата в core-модель.
func ChatToCore(chat repository_model.Chat) core_model.Chat {
	return core_model.Chat{
		ID:        chat.ID,
		Type:      core_model.ChatType(chat.Type),
		CreatedAt: chat.CreatedAt,
	}
}

// ChatsToCore преобразует список repository-моделей чатов
// в список core-моделей.
func ChatsToCore(chats []repository_model.Chat) []core_model.Chat {
	result := make([]core_model.Chat, len(chats))
	for i, chat := range chats {
		result[i] = ChatToCore(chat)
	}
	return result
}

// MessageToCore преобразует repository-модель сообщения в core-модель.
func MessageToCore(message repository_model.Message) core_model.Message {
	return core_model.Message{
		ID:        message.ID,
		ChatID:    message.ChatID,
		SenderID:  message.SenderID,
		Text:      message.Text,
		CreatedAt: message.CreatedAt,
	}
}

// MessagesToCore преобразует список repository-моделей сообщений
// в список core-моделей.
func MessagesToCore(messages []repository_model.Message) []core_model.Message {
	result := make([]core_model.Message, len(messages))

	for i, message := range messages {
		result[i] = MessageToCore(message)
	}

	return result
}
