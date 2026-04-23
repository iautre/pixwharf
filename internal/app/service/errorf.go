package service

import (
	"errors"

	"github.com/iautre/gowk"
)

func errorf(msg string) error {
	return errors.New(msg)
}

func nowTime() *gowk.Time {
	return gowk.Now()
}
