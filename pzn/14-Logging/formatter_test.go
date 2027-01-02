package logging

import (
	"testing"

	"github.com/sirupsen/logrus"
)

func TestJSONFormatter(t *testing.T) {
	logger := logrus.New()

	logger.SetFormatter(&logrus.JSONFormatter{})

	logger.Info("Hello Formatter")
	logger.Error("Hello Formatter")
}
