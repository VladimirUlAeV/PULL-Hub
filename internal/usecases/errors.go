package usecases

import (
	"Hub/internal/entities"
	"errors"
)

func extractUserError(err error) error {
	var userErr *entities.UserError
	
	if errors.As(err, &userErr) {
		return userErr
	}

	return entities.ErrUnknown
}

var (
	ErrEmptyUrl = &entities.UserError{Msg:"Пустая ссылка"}
	ErrInvalidUrl = &entities.UserError{Msg:"Введите ссылку"}
)
