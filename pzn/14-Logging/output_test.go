package logging

import (
	"os"
	"testing"

	"github.com/sirupsen/logrus"
	"github.com/stretchr/testify/assert"
)

func TestOutput(t *testing.T) {
	logger := logrus.New()

	file, err := os.OpenFile("application.log", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	assert.Nil(t, err)
	defer file.Close()

	logger.SetOutput(file)

	logger.Info("masukkkk pak eko")
}

func TestMultipleOutput(t *testing.T) {
	logger := logrus.New()

	file, err := os.OpenFile("application.log", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	assert.Nil(t, err)
	defer file.Close()

	logger.SetOutput(file)
	logger.Info("masuk ke terminal dan file")
	logger.Trace("test trace")
}
