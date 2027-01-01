package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

// Kedua test ini tidak butuh MySQL: request ditolak sebelum query dijalankan.

func TestUnauthorized(t *testing.T) {
	server := InitializedServer()
	request := httptest.NewRequest(http.MethodGet, "/api/categories", nil)
	recorder := httptest.NewRecorder()

	server.Handler.ServeHTTP(recorder, request)

	assert.Equal(t, http.StatusUnauthorized, recorder.Code)
}

func TestCreateCategoryInvalid(t *testing.T) {
	server := InitializedServer()
	request := httptest.NewRequest(http.MethodPost, "/api/categories", strings.NewReader(`{"name":""}`))
	request.Header.Set("X-API-Key", "RAHASIA")
	recorder := httptest.NewRecorder()

	server.Handler.ServeHTTP(recorder, request)

	assert.Equal(t, http.StatusBadRequest, recorder.Code)
}
