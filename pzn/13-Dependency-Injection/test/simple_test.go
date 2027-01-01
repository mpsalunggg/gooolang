package test

import (
	"13-Dependency-Injection/simple"
	"testing"

	"github.com/stretchr/testify/assert"
)

// func TestManual(t *testing.T) {
// 	repository := simple.NewSimpleRepository()
// 	service := simple.NewSimpleService(repository)

// 	assert.NotNil(t, service)
// }

// func TestWire(t *testing.T) {
// 	service := simple.InitializedService()
// 	assert.NotNil(t, service)
// }

func TestSimpleServiceError(t *testing.T) {
	service, err := simple.InitializedService(true)
	assert.NotNil(t, err)
	assert.Nil(t, service)
}

func TestSimpleServiceSuccess(t *testing.T) {
	service, err := simple.InitializedService(false)
	assert.Nil(t, err)
	assert.NotNil(t, service)
}

func TestFooBarUsingValue(t *testing.T) {
	first := simple.InitializedFooBarUsingValue()
	second := simple.InitializedFooBarUsingValue()

	assert.Same(t, first.Foo, second.Foo)
	assert.Same(t, first.Bar, second.Bar)
}

func TestConnection(t *testing.T) {
	connection, cleanUp := simple.InitializedConnection("database")

	assert.NotNil(t, connection)
	cleanUp()
}
