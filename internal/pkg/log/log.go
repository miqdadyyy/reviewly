// wire:ignore

package log

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"runtime"
	"strings"
	"time"

	rotatelogs "github.com/lestrrat-go/file-rotatelogs"
	"github.com/rifflock/lfshook"
	"github.com/sirupsen/logrus"

	"github.com/Aincrads/go-project-template/internal/constant"
	"github.com/Aincrads/go-project-template/internal/pkg/config"
)

type ILogger interface {
	Debug(args ...interface{})
	Debugf(format string, args ...interface{})
	Info(args ...interface{})
	Infof(format string, args ...interface{})
	Warn(args ...interface{})
	Warnf(format string, args ...interface{})
	Error(args ...interface{})
	Errorf(format string, args ...interface{})
	WithField(key string, value interface{}) ILogger
	WithFields(fields map[string]interface{}) ILogger
	WithContext(ctx context.Context) ILogger
}

type LogConfig struct {
	StdoutFile string
	StderrFile string
	Level      string
}

type Logger struct {
	logger      *logrus.Logger
	contextData []constant.ContextKey
}

type Entry struct {
	entry       *logrus.Entry
	contextData []constant.ContextKey
}

type Fields map[string]interface{}

var (
	logger      = logrus.New()
	contextData []constant.ContextKey
)

func InitLogger(cfg config.Config, ctxData []constant.ContextKey, instanceType string) *Logger {
	formatter := &logrus.JSONFormatter{
		TimestampFormat: "2006-01-02 15:04:05",
	}

	if cfg.Log.File.Enable {
		logPath := fmt.Sprintf(cfg.Log.File.StdOut, instanceType)

		if cfg.Log.File.Rotation {
			logWriter, err := rotatelogs.New(
				logPath+".%Y%m%d%H%M",
				rotatelogs.WithMaxAge(time.Hour*time.Duration(24*7)),
				rotatelogs.WithRotationTime(time.Hour*time.Duration(24)),
			)
			if err != nil {
				log.Fatal(err)
			}

			writerMap := lfshook.WriterMap{
				logrus.PanicLevel: logWriter,
				logrus.FatalLevel: logWriter,
				logrus.ErrorLevel: logWriter,
				logrus.WarnLevel:  logWriter,
				logrus.InfoLevel:  logWriter,
				logrus.DebugLevel: logWriter,
			}
			logger.Hooks.Add(lfshook.NewHook(writerMap, formatter))
		} else {
			pathMap := lfshook.PathMap{
				logrus.PanicLevel: logPath,
				logrus.FatalLevel: logPath,
				logrus.ErrorLevel: logPath,
				logrus.WarnLevel:  logPath,
				logrus.InfoLevel:  logPath,
				logrus.DebugLevel: logPath,
			}

			logger.Hooks.Add(lfshook.NewHook(pathMap, formatter))
		}
	}

	logger.SetFormatter(formatter)
	logger.SetLevel(logrus.DebugLevel)

	contextData = ctxData

	return &Logger{
		logger:      logger,
		contextData: ctxData,
	}
}

func getContextValue(
	ctx context.Context,
	key constant.ContextKey,
	entry *logrus.Entry,
) *logrus.Entry {
	file, line := callerFileAndLine(3)
	value := ctx.Value(key)
	if value != nil {
		fields := logrus.Fields{}
		keyString := string(key)

		switch value := value.(type) {
		case context.Context:
			{
				childContext := value
				childContextMap := map[string]interface{}{}
				for _, key := range contextData {
					if value := childContext.Value(key); value != nil {
						childContextMap[string(key)] = value
					}
				}
				stringifiedDataBytes, _ := json.Marshal(childContextMap)
				fields[keyString] = string(stringifiedDataBytes)
			}
		default:
			fields[keyString] = value
		}
		fields["source_file"] = fmt.Sprintf("%s:%d", file, line)

		entry = entry.WithFields(fields)
	}
	return entry
}

// callerFileAndLine get the file and line of caller
func callerFileAndLine(skip int) (string, int) {
	_, file, line, ok := runtime.Caller(skip)
	if !ok {
		file = "<???>"
		line = 1
	} else {
		file = formatFilePath(file)
	}

	return file, line
}

// formatFilePath get caller file paths to be displayed in log
func formatFilePath(f string) string {
	paths := strings.Split(f, "/")
	paths = paths[len(paths)-4:]
	return strings.Join(paths, "/")
}

func Debug(args ...interface{}) {
	file, line := callerFileAndLine(2)
	logger.WithField("source_file", fmt.Sprintf("%s:%d", file, line)).Debug(args...)
}

func Debugf(format string, args ...interface{}) {
	file, line := callerFileAndLine(2)
	logger.WithField("source_file", fmt.Sprintf("%s:%d", file, line)).Debugf(format, args...)
}

func Info(args ...interface{}) {
	file, line := callerFileAndLine(2)
	logger.WithField("source_file", fmt.Sprintf("%s:%d", file, line)).Info(args...)
}

func Infof(format string, args ...interface{}) {
	file, line := callerFileAndLine(2)
	logger.WithField("source_file", fmt.Sprintf("%s:%d", file, line)).Infof(format, args...)
}

func (en *Entry) Warn(args ...interface{}) {
	file, line := callerFileAndLine(2)
	logger.WithField("source_file", fmt.Sprintf("%s:%d", file, line)).Warn(args...)
}

func (en *Entry) Warnf(format string, args ...interface{}) {
	file, line := callerFileAndLine(2)
	logger.WithField("source_file", fmt.Sprintf("%s:%d", file, line)).Warnf(format, args...)
}

func Error(args ...interface{}) {
	file, line := callerFileAndLine(2)
	logger.WithField("source_file", fmt.Sprintf("%s:%d", file, line)).Error(args...)
}

func Errorf(format string, args ...interface{}) {
	file, line := callerFileAndLine(2)
	logger.WithField("source_file", fmt.Sprintf("%s:%d", file, line)).Errorf(format, args...)
}

func WithField(key string, value interface{}) ILogger {
	entry := logger.WithField(key, value)
	return &Entry{entry: entry, contextData: contextData}
}

func WithFields(fields map[string]interface{}) ILogger {
	entry := logrus.NewEntry(logger)
	for k, v := range fields {
		entry = entry.WithField(k, v)
	}
	return &Entry{entry: entry, contextData: contextData}
}

func WithContext(ctx context.Context) ILogger {
	entry := logrus.NewEntry(logger)
	for _, v := range contextData {
		entry = getContextValue(ctx, v, entry)
	}
	return &Entry{entry: entry, contextData: contextData}
}

func (en *Entry) Debug(args ...interface{}) {
	file, line := callerFileAndLine(2)
	en.entry.WithField("source_file", fmt.Sprintf("%s:%d", file, line)).Debug(args...)
}

func (en *Entry) Debugf(format string, args ...interface{}) {
	file, line := callerFileAndLine(2)
	en.entry.WithField("source_file", fmt.Sprintf("%s:%d", file, line)).Debugf(format, args...)
}

func (en *Entry) Info(args ...interface{}) {
	file, line := callerFileAndLine(2)
	en.entry.WithField("source_file", fmt.Sprintf("%s:%d", file, line)).Info(args...)
}

func (en *Entry) Infof(format string, args ...interface{}) {
	file, line := callerFileAndLine(2)
	en.entry.WithField("source_file", fmt.Sprintf("%s:%d", file, line)).Infof(format, args...)
}

func (en *Entry) Error(args ...interface{}) {
	file, line := callerFileAndLine(2)
	en.entry.WithField("source_file", fmt.Sprintf("%s:%d", file, line)).Error(args...)
}

func (en *Entry) Errorf(format string, args ...interface{}) {
	file, line := callerFileAndLine(2)
	en.entry.WithField("source_file", fmt.Sprintf("%s:%d", file, line)).Errorf(format, args...)
}

func (en *Entry) WithField(key string, value interface{}) ILogger {
	entry := en.entry.WithField(key, value)
	en.entry = entry
	return en
}

func (en *Entry) WithFields(fields map[string]interface{}) ILogger {
	entry := en.entry
	for k, v := range fields {
		entry = entry.WithField(k, v)
	}
	en.entry = entry
	return en
}

func (en *Entry) WithContext(ctx context.Context) ILogger {
	entry := en.entry
	for _, v := range en.contextData {
		entry = getContextValue(ctx, v, entry)
	}
	en.entry = entry
	return en
}
