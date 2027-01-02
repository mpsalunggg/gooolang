package logging

import (
	"fmt"
	"testing"

	"github.com/sirupsen/logrus"
)

type AlertHook struct{}

func (h *AlertHook) Levels() []logrus.Level {
	return []logrus.Level{logrus.ErrorLevel, logrus.WarnLevel}
}

func (h *AlertHook) Fire(entry *logrus.Entry) error {
	fmt.Println("alert: ", entry.Level, entry.Message)
	return nil
}

func TestHook(t *testing.T) {
	logger := logrus.New()

	logger.AddHook(&AlertHook{})

	logger.Info("tidak memicu hoook")
	logger.Warn("stock habis")
	logger.Error("database mati")
}
