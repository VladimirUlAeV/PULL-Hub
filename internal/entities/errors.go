package entities

type UserError struct {
	msg string
}

func (e *UserError) Error() string {
	return e.msg
}

func EditErr(s string) *UserError {
	return &UserError{
		msg: s,
	}
}

var (
	ErrUnknown             = &UserError{msg: "Неизвестная ошибка."}
	ErrNotSupport          = &UserError{msg: "Неподдерживаемая ссылка."}
	ErrNetwork             = &UserError{msg: "Нет соединения с сайтом. Проверьте интернет или настройки VPN."}
	ErrNotFound            = &UserError{msg: "Страница не найдена или скрыта на сайте."}
	ErrNotVideo            = &UserError{msg: "Видеоматериалы(или плейлисты) не найдены."}
	ErrEpisodeVoice        = &UserError{msg: "В выбранной озвучке нет этой серии. Попробуйте другую студию."}
	ErrSiteParse           = &UserError{msg: "Не удалось разобрать ответ сайта."}
	ErrEmptyUrl            = &UserError{msg: "Введите ссылку."}
	ErrInvalidUrl          = &UserError{msg: "Некорректная ссылка."}
	ErrUpdateSetting       = &UserError{msg: "Не удалось применить настройки."}
	ErrResetSetting        = &UserError{msg: "Не удалось сбросить настройки."}
	ErrQualitySetting      = &UserError{msg: "Указано недопустимое значение в приоритете качества."}
	ErrSaveDefault         = &UserError{msg: "Указано недопустимое значение в настройках сохранения по умолчанию."}
	ErrDownloadReq         = &UserError{msg: "Ошибка скачивания."}
	ErrDownloadDir         = &UserError{msg: "Нет доступа к папке сохранения или не хватает места на диске."}
	ErrDownloadTooLongPath = &UserError{msg: "Слишком длинный путь сохранения, поменяйте путь сохранения по умолчанию и повторите еще раз."}
)
