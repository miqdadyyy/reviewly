package errors

type IError interface {
	Error() string
	GetHttpCode() int
	GetMessage() string
	GetSysMessage() error
}

type Error struct {
	Code     int
	Message  string
	SysError error
}

func (e *Error) GetSysMessage() error {
	return e.SysError
}

func (e *Error) Error() string {
	if e.SysError != nil {
		return e.SysError.Error()
	}

	return e.Message
}

func (e *Error) GetHttpCode() int {
	return e.Code
}

func (e *Error) GetMessage() string {
	return e.Message
}

func New(code int, err error) IError {
	return &Error{
		Code:     code,
		Message:  err.Error(),
		SysError: err,
	}
}
