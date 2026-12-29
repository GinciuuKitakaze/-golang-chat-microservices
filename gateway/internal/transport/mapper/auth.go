package transport_mapper

import (
	core_model "github.com/GinciuuKitakaze/gateway/internal/core/model"
	"github.com/GinciuuKitakaze/gateway/internal/transport/dto"
)

// ToDomainRegister — преобразует DTO регистрации
// во внутреннюю модель Gateway.
func ToDomainRegister(req dto.RegisterRequest) core_model.Register {
	return core_model.Register{
		Name:     req.Name,
		Email:    req.Email,
		Phone:    req.Phone,
		Password: req.Password,
	}
}

// ToDTORegister — формирует HTTP-ответ после успешной регистрации.
func ToDTORegister(
	user core_model.User,
	tokenPair core_model.TokenPair,
) dto.RegisterResponse {
	return dto.RegisterResponse{
		User: dto.UserResponse{
			ID:    user.ID,
			Name:  user.Name,
			Email: user.Email,
			Phone: user.Phone,
		},
		TokenPair: dto.TokenPairResponse{
			AccessToken:  tokenPair.AccessToken,
			RefreshToken: tokenPair.RefreshToken,
		},
	}
}

// ToDomainLogin — преобразует DTO авторизации
// во внутреннюю модель Gateway.
func ToDomainLogin(req dto.LoginRequest) core_model.Login {
	return core_model.Login{
		EmailOrPhone: req.EmailOrPhone,
		Password:     req.Password,
	}
}

// ToDTOTokenPair — преобразует внутреннюю пару токенов
// в HTTP DTO ответа.
func ToDTOTokenPair(
	tokenPair core_model.TokenPair,
) dto.TokenPairResponse {
	return dto.TokenPairResponse{
		AccessToken:  tokenPair.AccessToken,
		RefreshToken: tokenPair.RefreshToken,
	}
}

// ToDomainAuthLogout — преобразует DTO выхода
// во внутреннюю модель AuthLogout.
func ToDomainAuthLogout(
	req dto.AuthLogoutRequest,
) core_model.AuthLogout {
	return core_model.AuthLogout{
		AccessToken:  req.AccessToken,
		RefreshToken: req.RefreshToken,
	}
}
