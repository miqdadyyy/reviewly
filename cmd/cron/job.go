package main

import (
	"github.com/rizalgowandy/cronx"

	"github.com/Aincrads/go-project-template/internal/constant"
)

func InitializeJobs(manager *cronx.Manager) {
	handler := InitHandler()

	_ = manager.ScheduleFunc("* * * * *", constant.CronExample, handler.HandleExample)
}
