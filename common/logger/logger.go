package logger

import (
	"fmt"
	"io"
	"os"

	"github.com/natefinch/lumberjack"
	"github.com/sirupsen/logrus"
)

type LogConfig struct {
	Path       string
	MaxSize    int
	MaxAge     int
	MaxBackups int
	Compress   bool
	LogLevel   string
	SubSystem  string
}

type Logger struct {
	logger *logrus.Entry
}

func (log *Logger) Info(format string, a ...interface{}) {

	if log.logger != nil {
		msg := fmt.Sprintf(format, a...)
		log.logger.Info(msg)
	}
}

func (log *Logger) Debug(format string, a ...interface{}) {

	if log.logger != nil {
		msg := fmt.Sprintf(format, a...)
		log.logger.Debug(msg)
	}
}

func (log *Logger) Error(format string, a ...interface{}) {

	if log.logger != nil {
		msg := fmt.Sprintf(format, a...)
		log.logger.Error(msg)
	}
}

func LogSystemInit(config *LogConfig) Logger {
	log := Logger{
		logger: logrus.NewEntry(logrus.StandardLogger()),
	}

	if config == nil {
		return log
	}

	var writer io.Writer

	if config.Path == "" {
		writer = os.Stdout
	} else {
		writer = &lumberjack.Logger{
			Filename:   config.Path,
			MaxSize:    config.MaxSize,
			MaxAge:     config.MaxAge,
			MaxBackups: config.MaxBackups,
			Compress:   config.Compress,
		}
	}

	log.logger.Logger.SetOutput(writer)

	level := logrus.InfoLevel

	switch config.LogLevel {
	case "debug":
		level = logrus.DebugLevel
	case "info":
		level = logrus.InfoLevel
	case "error":
		level = logrus.ErrorLevel
	default:
		level = logrus.InfoLevel
	}

	log.logger.Logger.SetLevel(level)
	log.logger.Logger.SetFormatter(new(logrus.JSONFormatter))

	if config.SubSystem != "" {
		log.logger = log.logger.WithField("subsystem", config.SubSystem)
	}
	log.logger.Info("Log system init success")
	return log
}
