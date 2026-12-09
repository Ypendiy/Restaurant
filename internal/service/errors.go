package service

import (
	"errors"

	"github.com/Ypendiy/Restaurant/internal/storage"
)

type ErrorKind int

const (
	KindInvalid  ErrorKind = iota + 1 // неверные данные (400)
	KindNotFound                      // не найдено (404)
	KindConflict                      // конфликт с текущими данными (409)
)

// AppError - ошибка, понятная обработчикам
type AppError struct {
	Kind    ErrorKind
	Message string
}

func (e *AppError) Error() string {
	return e.Message
}

func invalid(message string) error {
	return &AppError{Kind: KindInvalid, Message: message}
}

func notFound(message string) error {
	return &AppError{Kind: KindNotFound, Message: message}
}

func conflict(message string) error {
	return &AppError{Kind: KindConflict, Message: message}
}

func fromStorage(err error, notFoundMessage string) error {
	if errors.Is(err, storage.ErrNotFound) {
		return notFound(notFoundMessage)
	}
	return err
}
