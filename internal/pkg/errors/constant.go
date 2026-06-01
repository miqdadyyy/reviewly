package errors

import "errors"

var (
	ErrConsumerGroupRequired = errors.New("consumer group is required")
)
