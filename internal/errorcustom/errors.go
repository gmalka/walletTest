package errorcustom

import (
    "fmt"
)

type CustomError struct {
    msg   string
    code  int

    cause error
}

func New(msg string) CustomError {
    return CustomError{
        msg:  msg,
    }
}

func (e CustomError) WithCause(err error) CustomError {
    e.cause = err
    return e
}

func (e CustomError) WithCode(code  int) CustomError {
    e.code = code
    return e
}

func (e CustomError) WithMsg(msg string) CustomError {
    if e.msg == "" {
        e.msg = msg
        return e
    }
    
    e.msg = fmt.Sprintf("%s: %s", msg, e.msg)
    return e
}

func (e CustomError) Code() int {
    return e.code
}

func (e CustomError) Message() string {
    return e.msg
}

func (e CustomError) Error() string {
    if e.cause != nil {
        return fmt.Sprintf("%s: %v", e.msg, e.cause)
    }

    return e.msg
}