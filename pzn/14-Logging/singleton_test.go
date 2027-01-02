package logging

import (
	"testing"

	"github.com/sirupsen/logrus"
)

func TestSingleton(t *testing.T) {
	logrus.Info("pakai logger")

	logrus.SetFormatter(&logrus.JSONFormatter{})

	logrus.Info("formatter berubah")
}
