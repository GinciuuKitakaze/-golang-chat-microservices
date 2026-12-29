package service

import (
	"context"
	"fmt"
	"uuid"

	core_model "github.com/GinciuuKitakaze/gateway/internal/core/model"
)

// CreateUser — создаёт пользователя напрямую через Users Service.
//
// Этот метод можно использовать отдельно от Register,
// например для внутренних или административных сценариев.
func (s *GatewayService) CreateUser(
	ctx context.Context,
	req core_model.User,
) (core_model.User, error) {

	user, err := s.usersService.CreateUser(ctx, req)
	if err != nil {
		return core_model.User{}, fmt.Errorf(
			"create user: %w",
			err,
		)
	}

	return user, nil
}

// GetUser — получает пользователя по ID.
func (s *GatewayService) GetUser(
	ctx context.Context,
	userID uuid.UUID,
) (core_model.User, error) {

	user, err := s.usersService.GetUser(ctx, userID)
	if err != nil {
		return core_model.User{}, fmt.Errorf(
			"get user: %w",
			err,
		)
	}

	return user, nil
}

// GetUsers — возвращает список пользователей с пагинацией.
func (s *GatewayService) GetUsers(
	ctx context.Context,
	limit,
	offset uint32,
) ([]core_model.User, error) {

	users, err := s.usersService.GetUsers(ctx, limit, offset)
	if err != nil {
		return nil, fmt.Errorf(
			"get users: %w",
			err,
		)
	}

	return users, nil
}

// DeleteUser — полностью удаляет пользовательские данные.
//
// Сначала удаляются credentials и refresh tokens из Auth Service,
// затем профиль пользователя удаляется из Users Service.
func (s *GatewayService) DeleteUser(
	ctx context.Context,
	userID uuid.UUID,
) (core_model.User, error) {

	// Сначала удаляем auth-данные пользователя.
	if err := s.authService.DeleteUserAuthData(ctx, userID); err != nil {
		return core_model.User{}, fmt.Errorf(
			"delete auth data: %w",
			err,
		)
	}

	// После удаления auth-данных удаляем профиль пользователя.
	user, err := s.usersService.DeleteUser(ctx, userID)
	if err != nil {
		// Здесь возможен partial failure:
		// auth-данные уже удалены, а профиль пользователя остался.
		//
		// Без Saga / Outbox нормально откатить эту операцию нельзя.
		return core_model.User{}, fmt.Errorf(
			"delete user after auth data was already deleted: %w",
			err,
		)
	}

	return user, nil
}

// UpdateUser — обновляет данные пользователя в Users Service.
func (s *GatewayService) UpdateUser(
	ctx context.Context,
	req core_model.UpdateUser,
) (core_model.User, error) {

	user, err := s.usersService.UpdateUser(ctx, req)
	if err != nil {
		return core_model.User{}, fmt.Errorf(
			"update user: %w",
			err,
		)
	}

	return user, nil
}
