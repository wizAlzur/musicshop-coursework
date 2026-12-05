package fault

import "errors"

type Error struct {
	Code    string
	Message string
}

func (e *Error) Error() string       { return e.Message }
func New(code, message string) error { return &Error{Code: code, Message: message} }
func Code(err error) string {
	var e *Error
	if errors.As(err, &e) {
		return e.Code
	}
	return "internal"
}
func Message(err error) string {
	var e *Error
	if errors.As(err, &e) {
		return e.Message
	}
	return "internal server error"
}
