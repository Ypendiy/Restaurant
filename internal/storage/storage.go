package storage

import (
	"errors"

	"gorm.io/gorm"
)

var ErrNotFound = errors.New("запись не найдена")

func convertError(err error) error {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return ErrNotFound
	}
	return err
}
