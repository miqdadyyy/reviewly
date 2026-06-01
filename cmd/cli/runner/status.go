package runner

import (
	"fmt"
	"net"
	"time"

	processstats "github.com/shirou/gopsutil/v4/process"

	"github.com/Aincrads/go-project-template/internal/constant"
	"github.com/Aincrads/go-project-template/internal/pkg/config"
)

type ServiceStatus struct {
	Name      string
	BindHost  string
	Port      int
	Listening bool
	State     string
	Details   string
}

type ProcessStatus struct {
	Running        bool
	StalePID       bool
	PID            int
	StartedAt      time.Time
	Uptime         time.Duration
	CPUPercent     float64
	MemoryRSS      uint64
	ExecutablePath string
	PIDFilePath    string
	LogPath        string
	HTTP           ServiceStatus
	Cron           ServiceStatus
	Worker         ServiceStatus
}

func GetStatus(cfg config.Config) (ProcessStatus, error) {
	status := ProcessStatus{
		PIDFilePath: pidFilePath,
		LogPath:     resolveBackgroundLogPath(cfg),
		HTTP: ServiceStatus{
			Name:     "HTTP",
			BindHost: cfg.HttpApp.Host,
			Port:     cfg.HttpApp.Port,
			State:    "stopped",
		},
		Cron: ServiceStatus{
			Name:     "Cron",
			BindHost: cfg.CronApp.Host,
			Port:     cfg.CronApp.Port,
			State:    "stopped",
		},
		Worker: ServiceStatus{
			Name:    "Worker",
			State:   "stopped",
			Details: workerProviderLabel(cfg),
		},
	}

	running, pid, err := inspectPIDFile()
	if err != nil {
		return status, err
	}

	status.PID = pid
	if !running {
		status.StalePID = pid != 0
		return status, nil
	}

	proc, err := processstats.NewProcess(int32(pid))
	if err != nil {
		return status, fmt.Errorf("load process stats: %w", err)
	}

	createdAtMillis, err := proc.CreateTime()
	if err != nil {
		return status, fmt.Errorf("read process start time: %w", err)
	}

	memoryInfo, err := proc.MemoryInfo()
	if err != nil {
		return status, fmt.Errorf("read process memory info: %w", err)
	}

	cpuPercent, err := proc.CPUPercent()
	if err != nil {
		return status, fmt.Errorf("read process cpu usage: %w", err)
	}

	executablePath, err := proc.Exe()
	if err != nil {
		return status, fmt.Errorf("read process executable path: %w", err)
	}

	status.Running = true
	status.StartedAt = time.UnixMilli(createdAtMillis)
	status.Uptime = time.Since(status.StartedAt)
	status.CPUPercent = cpuPercent
	status.MemoryRSS = memoryInfo.RSS
	status.ExecutablePath = executablePath
	status.HTTP.Listening = isPortReachable(status.HTTP.BindHost, status.HTTP.Port)
	status.HTTP.State = serviceState(status.HTTP.Listening)
	status.Cron.Listening = isPortReachable(status.Cron.BindHost, status.Cron.Port)
	status.Cron.State = serviceState(status.Cron.Listening)
	status.Worker.State = "running"

	return status, nil
}

func workerProviderLabel(cfg config.Config) string {
	switch cfg.WorkerApp.Provider {
	case constant.WorkerProviderNATS:
		return "provider=nats"
	default:
		if cfg.WorkerApp.Provider == "" {
			return "provider=unknown"
		}
		return fmt.Sprintf("provider=%s", cfg.WorkerApp.Provider)
	}
}

func isPortReachable(host string, port int) bool {
	targetHost := host
	if targetHost == "" || targetHost == "0.0.0.0" || targetHost == "::" {
		targetHost = "127.0.0.1"
	}

	connection, err := net.DialTimeout("tcp", fmt.Sprintf("%s:%d", targetHost, port), 500*time.Millisecond)
	if err != nil {
		return false
	}
	_ = connection.Close()
	return true
}

func serviceState(listening bool) string {
	if listening {
		return "running"
	}
	return "not listening"
}
