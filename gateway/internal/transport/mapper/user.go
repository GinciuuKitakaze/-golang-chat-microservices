package transport_mapper

import (
	"uuid"

	core_model "github.com/GinciuuKitakaze/gateway/internal/core/model"
	"github.com/GinciuuKitakaze/gateway/internal/transport/dto"
)

// ToDomainUser — преобразует DTO пользователя
// во внутреннюю модель Gateway.
func ToDomainUser(
	user dto.UserRequest,
) core_model.User {
	return core_model.User{
		Name:  user.Name,
		Email: user.Email,
		Phone: user.Phone,
	}
}

// ToDTOUser — преобразует внутреннюю модель пользователя
// в HTTP DTO ответа.
func ToDTOUser(
	user core_model.User,
) dto.UserResponse {
	return dto.UserResponse{
		ID:    user.ID,
		Name:  user.Name,
		Email: user.Email,
		Phone: user.Phone,
	}
}

// ToDTOUsers — преобразует список пользователей
// в список HTTP DTO.
func ToDTOUsers(
	users []core_model.User,
) []dto.UserResponse {
	res := make([]dto.UserResponse, len(users))

	for i, user := range users {
		res[i] = ToDTOUser(user)
	}

	return res
}

// ToDomainUpdateUser — объединяет ID пользователя из path
// и изменяемые поля из HTTP body.
func ToDomainUpdateUser(
	userID uuid.UUID,
	req dto.UpdateUserRequest,
) core_model.UpdateUser {
	return core_model.UpdateUser{
		ID:    userID,
		Name:  req.Name,
		Email: req.Email,
		Phone: req.Phone,
	}
}
