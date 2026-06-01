package constant

type ContextKey string

const (
	ContextRequestStartTime  ContextKey = "request_start_time"
	ContextRequestFinishTime ContextKey = "request_finish_time"
	ContextRequestUUID       ContextKey = "request_uuid"

	ContextWorkerConsumerName ContextKey = "worker_consumer_name"
	ContextWorkerMessageID    ContextKey = "worker_message_id"
	ContextWorkerTopic        ContextKey = "worker_topic"

	ContextUserID ContextKey = "user_id"

	ContextCronName ContextKey = "cron_job_name"
)
