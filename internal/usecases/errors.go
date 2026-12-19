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
	ErrUpdateSetting = &entities.UserError{Msg: "Не удалось применить настройки"}
	ErrResetSetting = &entities.UserError{Msg: "Не удалось сбросить настройки"}
	ErrQualitySetting = &entities.UserError{Msg: "Указано недопустимое значение в приоритете качества"}
	ErrHistorySetting = &entities.UserError{Msg:"Указано недопустимое значение в настройках историй"}
	ErrSaveDefault = &entities.UserError{Msg: "Указано недопустимое значение в настройках сохранения по умолчанию"}
	ErrDownloadReq = &entities.UserError{Msg: "Ошибка скачивания"}
	ErrDownloadDir = &entities.UserError{Msg: "Ошибка создания папки для сохранения или нехватка места на выбранном диске"}
)
