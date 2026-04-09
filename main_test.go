package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCafeWhenNegative(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	requests := []struct {
		request string
		status  int
		message string
	}{
		{"/cafe", http.StatusBadRequest, "unknown city"},
		{"/cafe?city=omsk", http.StatusBadRequest, "unknown city"},
		{"/cafe?city=tula&count=na", http.StatusBadRequest, "incorrect count"},
	}
	for _, v := range requests {
		response := httptest.NewRecorder()
		req := httptest.NewRequest("GET", v.request, nil)
		handler.ServeHTTP(response, req)

		assert.Equal(t, v.status, response.Code)
		assert.Equal(t, v.message, strings.TrimSpace(response.Body.String()))
	}
}

func TestCafeWhenOk(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	requests := []string{
		"/cafe?count=2&city=moscow",
		"/cafe?city=tula",
		"/cafe?city=moscow&search=ложка",
	}
	for _, v := range requests {
		response := httptest.NewRecorder()
		req := httptest.NewRequest("GET", v, nil)

		handler.ServeHTTP(response, req)

		assert.Equal(t, http.StatusOK, response.Code)
	}
}

func TestCafeCount(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	city := "moscow" // Set testing city
	requests := []struct {
		count string // передаваемое значение count
		want  int    // ожидаемое количество кафе в ответе
	}{
		{"0", 0},
		{"1", 1},
		{"2", 2},
		{"100", min(100, len(cafeList[city]))},
	}
	basePath := "/cafe?city=" + city + "&count="
	for _, r := range requests {
		request := httptest.NewRequest("GET", basePath+r.count, nil)
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, request)
		require.Equal(t, http.StatusOK, response.Code)
		body, count := strings.TrimSpace(response.Body.String()), 0
		if body != "" {
			count = len(strings.Split(body, ","))
		}
		assert.Equal(t, r.want, count)
	}
}

func TestCafeSearch(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	city := "moscow" // Set testing city
	requests := []struct {
		search string // передаваемое значение search
		want   int    // ожидаемое количество кафе в ответе
	}{
		{"фасоль", 0},
		{"кофе", 2},
		{"вилка", 1},
	}
	basePath := "/cafe?city=" + city + "&search="
	for _, r := range requests {
		request := httptest.NewRequest("GET", basePath+r.search, nil)
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, request)
		require.Equal(t, http.StatusOK, response.Code)
		body, count := strings.TrimSpace(response.Body.String()), 0
		if body != "" {
			slice := strings.Split(body, ",")
			count = len(slice)
			for _, cafe := range slice {
				assert.True(t, strings.Contains(strings.ToLower(cafe), strings.ToLower(r.search)))
			}
		}
		assert.Equal(t, r.want, count)
	}
}
