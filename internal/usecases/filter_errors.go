package usecases

import (
	"Hub/internal/entities"
	"errors"
	"log/slog"
)

func filterErr(err error) error {
	if err == nil{
		return nil
	}
	var userErr *entities.UserError

	if errors.As(err, &userErr){
		if err != userErr{
			slog.Error("Фильтр обнаружил ошибку", "FullErr", err)
		}
		return userErr
	}

	slog.Error("Фильтр обнаружил неизвестную ошибку", "FullErr", err)
	return entities.ErrUnknown
}