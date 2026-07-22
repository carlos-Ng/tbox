package logger

import (
	"fmt"

	"github.com/coreos/go-systemd/journal"
	"github.com/sirupsen/logrus"
)

type JournalHook struct{}

var (
	severityMap = map[logrus.Level]journal.Priority{
		logrus.DebugLevel: journal.PriDebug,
		logrus.InfoLevel:  journal.PriInfo,
		logrus.WarnLevel:  journal.PriWarning,
		logrus.ErrorLevel: journal.PriErr,
		logrus.FatalLevel: journal.PriCrit,
		logrus.PanicLevel: journal.PriEmerg,
	}
)

func (hook *JournalHook) Fire(entry *logrus.Entry) error {
	msg := entry.Message

	for k, v := range entry.Data {
		msg += fmt.Sprintf(", %s=%v", k, v)
	}

	return journal.Send(msg, severityMap[entry.Level], map[string]string{})
}

// `Levels()` returns a slice of `Levels` the hook is fired for.
func (hook *JournalHook) Levels() []logrus.Level {
	return []logrus.Level{
		logrus.PanicLevel,
		logrus.FatalLevel,
		logrus.ErrorLevel,
		logrus.WarnLevel,
		logrus.InfoLevel,
		logrus.DebugLevel,
	}
}
