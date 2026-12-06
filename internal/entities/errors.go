package entities

type UserError struct {
	Msg string
}

func (e *UserError) Error() string {
	return e.Msg
}

var(
	ErrUnknown 		= &UserError{Msg: "Неизвестная ошибка"}
	ErrNotSupport 	= &UserError{Msg: "Не поддерживаемая ссылка"}
)