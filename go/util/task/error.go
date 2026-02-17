package task

import "errors"

var (
	StopTask  = errors.New("stop")
	AbortTask = errors.New("abort")
)

func IsAbort(err error) bool {
	return errors.Is(err, AbortTask)
}

func IsStop(err error) bool {
	return errors.Is(err, StopTask)
}
