package logger

import (
	"errors"
	"os"
	"testing"

	"github.com/sirupsen/logrus"
)

func Test_FileLogger(t *testing.T) {
	log := LogSystemInit(&LogConfig{
		Path:      "/tmp/test.log",
		LogLevel:  "debug",
		SubSystem: "test",
	})

	log.Info("test info log %d", 1)
	log.Debug("test debug log %s", "hehe")
	log.Error("test error log %v", 1.234)

	logrus.WithError(errors.New("hehehe")).Debug("This is debug log")
	logrus.WithField("pid", os.Getpid()).Info("This is info log")
	logrus.WithFields(logrus.Fields{
		"field1": "fieldtest",
		"field2": 123,
	}).Warn("this is warn log")
	logrus.Error("This is error log")
	t.Log("done")
}
