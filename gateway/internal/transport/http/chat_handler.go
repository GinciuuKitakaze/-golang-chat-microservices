package httptransport

import (
	"net/http"
	"uuid"

	core_errors "github.com/GinciuuKitakaze/gateway/internal/core/errors"
	"github.com/GinciuuKitakaze/gateway/internal/middleware"
	"github.com/GinciuuKitakaze/gateway/internal/transport/dto"
	http_response "github.com/GinciuuKitakaze/gateway/internal/transport/http/response"
	transport_mapper "github.com/GinciuuKitakaze/gateway/internal/transport/mapper"
	"github.com/GinciuuKitakaze/gateway/internal/validator"
)

// CreateChat создаёт direct-чат с выбранным пользователем.
//
// creator_id берётся из auth context,
// target_id — из HTTP body.
func (s *Server) CreateChat(
	rw http.ResponseWriter,
	r *http.Request,
) {
	responseHandler := http_response.NewHTTPResponseHandler(
		s.logger,
		rw,
	)

	// ID создателя чата берём из auth context.
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		responseHandler.ClientErrorResponse(
			core_errors.ErrUnauthenticated,
			"unauthenticated",
			http.StatusUnauthorized,
		)
		return
	}

	var req dto.ChatRequest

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
	chat := transport_mapper.ToDomainCreateChat(
		req,
		userID,
	)

	// Передаём создание чата в service-слой Gateway.
	createdChat, err := s.gatewayService.CreateChat(
		r.Context(),
		chat,
	)
	if err != nil {
		responseHandler.ErrorResponse(
			err,
			"create chat failed",
		)
		return
	}

	// Преобразуем внутреннюю модель в HTTP DTO.
	responseHandler.JSONResponse(
		transport_mapper.ToDTOChat(createdChat),
		http.StatusCreated,
	)
}

// GetChat возвращает чат по ID.
//
// chat_id берётся из path,
// user_id — из auth context.
func (s *Server) GetChat(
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

	// Получаем чат через service-слой Gateway.
	chat, err := s.gatewayService.GetChat(
		r.Context(),
		chatID,
		userID,
	)
	if err != nil {
		responseHandler.ErrorResponse(
			err,
			"get chat failed",
		)
		return
	}

	// Преобразуем внутреннюю модель в HTTP DTO.
	responseHandler.JSONResponse(
		transport_mapper.ToDTOChat(chat),
		http.StatusOK,
	)
}

// GetUserChats возвращает список чатов текущего пользователя.
//
// user_id берётся из auth context.
func (s *Server) GetUserChats(
	rw http.ResponseWriter,
	r *http.Request,
) {
	responseHandler := http_response.NewHTTPResponseHandler(
		s.logger,
		rw,
	)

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

	// Получаем список чатов пользователя через service-слой Gateway.
	chats, err := s.gatewayService.GetUserChats(
		r.Context(),
		userID,
	)
	if err != nil {
		responseHandler.ErrorResponse(
			err,
			"get user chats failed",
		)
		return
	}

	// Преобразуем список внутренних моделей в HTTP DTO.
	responseHandler.JSONResponse(
		transport_mapper.ToDTOChats(chats),
		http.StatusOK,
	)
}

// DeleteChat удаляет чат по ID.
//
// chat_id берётся из path,
// user_id — из auth context.
func (s *Server) DeleteChat(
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

	// Передаём удаление чата в service-слой Gateway.
	if err := s.gatewayService.DeleteChat(
		r.Context(),
		chatID,
		userID,
	); err != nil {
		responseHandler.ErrorResponse(
			err,
			"delete chat failed",
		)
		return
	}

	// Успешное удаление — тело ответа не требуется.
	responseHandler.NoContentResponse()
}
