package logging

import (
	"testing"

	"github.com/sirupsen/logrus"
)

func TestEntry(t *testing.T) {
	logger := logrus.New()
	logger.SetFormatter(&logrus.JSONFormatter{})

	entry := logger.WithField("requestId", "123")

	entry.Info("request masuk")
	entry.WithField("productId", 1).Info("product ada")
	entry.Info("request done")

}

func TestNewEntry(t *testing.T) {
	logger := logrus.New()

	entry := logrus.NewEntry(logger)

	entry.Info("entry created")
}
