package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCafeNegative(t *testing.T) {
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
	city := "moscow"

	totalInCity := len(cafeList[city])
	expectedFor100 := 100
	if totalInCity < 100 {
		expectedFor100 = totalInCity
	}

	requests := []struct {
		name  string
		count int
		want  int
	}{
		{
			name:  "count=0",
			count: 0,
			want:  0,
		},
		{
			name:  "count=1",
			count: 1,
			want:  1,
		},
		{
			name:  "count=2",
			count: 2,
			want:  2,
		},
		{
			name:  "count=100",
			count: 100,
			want:  expectedFor100,
		},
	}

	for _, tt := range requests {
		url := fmt.Sprintf("/cafe?city=%s&count=%d", city, tt.count)

		response := httptest.NewRecorder()
		request := httptest.NewRequest("GET", url, nil)

		handler := http.HandlerFunc(mainHandle)
		handler.ServeHTTP(response, request)
		assert.Equal(t, http.StatusOK, response.Code, "Код ответа должен быть 200 OK")

		body := response.Body.String()
		var got int

		if body == "" {
			got = 0
		} else {
			cafes := strings.Split(body, ",")
			got = len(cafes)
		}

		assert.Equal(t, tt.want, got, "Количество кафе в ответе не совпадает с ожидаемым")
	}
}

func TestCafeSearch(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)
	city := "moscow"

	requests := []struct {
		str           string
		expectedCount int
	}{
		{"фасоль", 0},
		{"кофе", 2},
		{"вилка", 1},
	}

	for _, v := range requests {
		response := httptest.NewRecorder()
		request := httptest.NewRequest("GET", fmt.Sprintf("/cafe?city=%s&search=%s", city, v.str), nil)

		handler.ServeHTTP(response, request)
		require.Equal(t, http.StatusOK, response.Code)

		cafes := strings.Split(strings.TrimSpace(response.Body.String()), ",")

		var count int
		search := strings.ToLower(v.str)
		for _, cafe := range cafes {

			isContains := strings.Contains(strings.ToLower(strings.TrimSpace(cafe)), search)
			if isContains {
				count++
			}
		}

		assert.Equal(t, v.expectedCount, count)
	}
}
