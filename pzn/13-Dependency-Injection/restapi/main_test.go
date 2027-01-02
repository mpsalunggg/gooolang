package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

// Kedua test ini tidak butuh MySQL: request ditolak sebelum query dijalankan.

func send(t *testing.T, request *http.Request) int {
	server, cleanup, err := InitializedServer()
	assert.Nil(t, err)
	defer cleanup()

	recorder := httptest.NewRecorder()
	server.Handler.ServeHTTP(recorder, request)
	return recorder.Code
}

func TestUnauthorized(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "/api/categories", nil)

	assert.Equal(t, http.StatusUnauthorized, send(t, request))
}

func TestCreateCategoryInvalid(t *testing.T) {
	request := httptest.NewRequest(http.MethodPost, "/api/categories", strings.NewReader(`{"name":""}`))
	request.Header.Set("X-API-Key", "RAHASIA")

	assert.Equal(t, http.StatusBadRequest, send(t, request))
}

func TestCreateProductInvalidPrice(t *testing.T) {
	body := strings.NewReader(`{"name":"Laptop","price":0,"categoryId":1}`)
	request := httptest.NewRequest(http.MethodPost, "/api/products", body)
	request.Header.Set("X-API-Key", "RAHASIA")

	assert.Equal(t, http.StatusBadRequest, send(t, request))
}
