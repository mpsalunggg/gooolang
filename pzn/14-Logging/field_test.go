package logging

import (
	"errors"
	"testing"

	"github.com/sirupsen/logrus"
)

func TestField(t *testing.T) {
	logger := logrus.New()
	logger.SetFormatter(&logrus.JSONFormatter{})

	logger.WithField("username", "puttt").Info("info login mas se")

	logger.WithFields(logrus.Fields{
		"productId": 1,
		"price":     2000,
	}).Info("product created!")

	logger.WithError(errors.New("Koneksi putus broh!")).Error("gagal")
}
