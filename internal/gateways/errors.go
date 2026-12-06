package gateways

import (
	"Hub/internal/entities"
	"errors"
)



var ( // Ошибки для пользователя
	ErrNetwork      = &entities.UserError{Msg: "Неудачное соединение. Проверьте доступ к сети интернет или включите/выключите VPN"}
	ErrNotFound     = &entities.UserError{Msg: "Аниме не найдено или скрыто на сайте"}
	ErrNotVideo     = &entities.UserError{Msg: "Видео не найдены"}
	ErrEpisodeVoice = &entities.UserError{Msg: "В выбранной озвучке нет этой серии. Попробуйте другую студию или качество"}
	ErrSiteParse    = &entities.UserError{Msg: "Не удалось разобрать ответ сайта"}
)

var( //Ошибки для программы
	ErrNotFoundMetaData = errors.New("Не найдены медиа данные")
)