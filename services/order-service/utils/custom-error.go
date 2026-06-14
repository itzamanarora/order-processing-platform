package utils

type AppError struct {
	Message       string
	InternalError error
	Code          int
}

func (e *AppError) Error() string {
	if e.InternalError != nil {
		return e.InternalError.Error()
	}
	return e.Message
}

func NewError(msg string, code int, interalErr error) *AppError {
	return &AppError{
		Message:       msg,
		InternalError: interalErr,
		Code:          code,
	}
}
