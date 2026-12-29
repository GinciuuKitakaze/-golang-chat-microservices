package httptransport

import (
	"net/http"
	"strconv"
	"uuid"

	core_errors "github.com/GinciuuKitakaze/gateway/internal/core/errors"
	"github.com/GinciuuKitakaze/gateway/internal/middleware"
	"github.com/GinciuuKitakaze/gateway/internal/transport/dto"
	http_response "github.com/GinciuuKitakaze/gateway/internal/transport/http/response"
	transport_mapper "github.com/GinciuuKitakaze/gateway/internal/transport/mapper"
	"github.com/GinciuuKitakaze/gateway/internal/validator"
)

// CreateMessage создаёт новое сообщение в указанном чате.
//
// chat_id берётся из path,
// sender_id — из auth context,
// text — из HTTP body.
func (s *Server) CreateMessage(
	rw http.ResponseWriter,
	r *http.Request,
) {
	responseHandler := http_response.NewHTTPResponseHandler(
		s.logger,
		rw,
	)

	// Получаем chat_id из path и преобразуем в UUID.
	chatID, err := uuid.Parse(r.PathValue("chatID"))
	if err != nil {
		responseHandler.ClientErrorResponse(
			err,
			"invalid chat id",
			http.StatusBadRequest,
		)
		return
	}

	// ID отправителя берём из auth context.
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		responseHandler.ClientErrorResponse(
			core_errors.ErrUnauthenticated,
			"unauthenticated",
			http.StatusUnauthorized,
		)
		return
	}

	var req dto.MessageRequest

	// Читаем и валидируем HTTP body.
	if err := validator.DecodeAndValidateRequest(r, &req); err != nil {
		responseHandler.ClientErrorResponse(
			err,
			"invalid request body",
			http.StatusBadRequest,
		)
		return
	}

	// Формируем внутреннюю модель Gateway.
	message := transport_mapper.ToDomainMessage(
		req,
		chatID,
		userID,
	)

	// Передаём создание сообщения в service-слой Gateway.
	createdMessage, err := s.gatewayService.CreateMessage(
		r.Context(),
		message,
	)
	if err != nil {
		responseHandler.ErrorResponse(
			err,
			"create message failed",
		)
		return
	}

	// Преобразуем внутреннюю модель в HTTP DTO.
	responseHandler.JSONResponse(
		transport_mapper.ToDTOMessage(createdMessage),
		http.StatusCreated,
	)
}

// GetMessages возвращает историю сообщений указанного чата.
//
// chat_id берётся из path,
// user_id — из auth context,
// limit и offset — из query-параметров.
func (s *Server) GetMessages(
	rw http.ResponseWriter,
	r *http.Request,
) {
	responseHandler := http_response.NewHTTPResponseHandler(
		s.logger,
		rw,
	)

	// Получаем chat_id из path и преобразуем в UUID.
	chatID, err := uuid.Parse(r.PathValue("chatID"))
	if err != nil {
		responseHandler.ClientErrorResponse(
			err,
			"invalid chat id",
			http.StatusBadRequest,
		)
		return
	}

	// ID пользователя берём из auth context.
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		responseHandler.ClientErrorResponse(
			core_errors.ErrUnauthenticated,
			"unauthenticated",
			http.StatusUnauthorized,
		)
		return
	}

	// Значения пагинации по умолчанию.
	limit := uint64(20)
	offset := uint64(0)

	// limit передаётся через query:
	// /api/v1/chats/{chatID}/messages?limit=20
	if value := r.URL.Query().Get("limit"); value != "" {
		parsed, err := strconv.ParseUint(value, 10, 64)
		if err != nil {
			responseHandler.ClientErrorResponse(
				err,
				"invalid limit",
				http.StatusBadRequest,
			)
			return
		}

		limit = parsed
	}

	// Нулевой limit заменяем значением по умолчанию.
	if limit == 0 {
		limit = 20
	}

	// Ограничиваем максимальное количество сообщений за один запрос.
	if limit > 100 {
		limit = 100
	}

	// offset также передаётся через query.
	if value := r.URL.Query().Get("offset"); value != "" {
		parsed, err := strconv.ParseUint(value, 10, 64)
		if err != nil {
			responseHandler.ClientErrorResponse(
				err,
				"invalid offset",
				http.StatusBadRequest,
			)
			return
		}

		offset = parsed
	}

	// Получаем сообщения через service-слой Gateway.
	messages, err := s.gatewayService.GetMessages(
		r.Context(),
		chatID,
		userID,
		limit,
		offset,
	)
	if err != nil {
		responseHandler.ErrorResponse(
			err,
			"get messages failed",
		)
		return
	}

	// Преобразуем список сообщений в HTTP DTO.
	responseHandler.JSONResponse(
		transport_mapper.ToDTOMessages(messages),
		http.StatusOK,
	)
}

// DeleteMessage удаляет сообщение по ID.
//
// message_id берётся из path,
// user_id — из auth context.
// Проверка права на удаление выполняется ниже по цепочке.
func (s *Server) DeleteMessage(
	rw http.ResponseWriter,
	r *http.Request,
) {
	responseHandler := http_response.NewHTTPResponseHandler(
		s.logger,
		rw,
	)

	// Получаем message_id из path и преобразуем в UUID.
	messageID, err := uuid.Parse(r.PathValue("messageID"))
	if err != nil {
		responseHandler.ClientErrorResponse(
			err,
			"invalid message id",
			http.StatusBadRequest,
		)
		return
	}

	// ID пользователя берём из auth context.
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		responseHandler.ClientErrorResponse(
			core_errors.ErrUnauthenticated,
			"unauthenticated",
			http.StatusUnauthorized,
		)
		return
	}

	// Передаём удаление сообщения в service-слой Gateway.
	if err := s.gatewayService.DeleteMessage(
		r.Context(),
		messageID,
		userID,
	); err != nil {
		responseHandler.ErrorResponse(
			err,
			"delete message failed",
		)
		return
	}

	// Успешное удаление — тело ответа не требуется.
	responseHandler.NoContentResponse()
}
