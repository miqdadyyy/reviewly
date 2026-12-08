package constant

import "time"

const (
	WorkerProviderRedis = "redis"
	WorkerProviderNSQ   = "nsq"
	WorkerProviderNATS  = "nats"

	WorkerDefaultMaxAttempts = 3
	WorkerRetryDelay         = 10 * time.Second
)
