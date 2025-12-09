package main

import (
	"net/http"
	"net/http/httptest"
	"strconv"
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
	handler := http.HandlerFunc(mainHandle)
	// total — сколько всего кафе в Москве
	total := len(cafeList["moscow"])
	// Таблица тестовых случаев:
	requests := []struct {
		count int
		want  int
	}{
		{count: 0, want: 0},
		{count: 1, want: 1},
		{count: 2, want: 2},
		{count: 100, want: min(100, total)},
	}
	// Перебираем все варианты
	for _, x := range requests {
		adress := "/cafe?city=moscow&count=" + strconv.Itoa(x.count)

		responce := httptest.NewRecorder()
		req := httptest.NewRequest("GET", adress, nil)
		handler.ServeHTTP(responce, req)
		require.Equal(t, http.StatusOK, responce.Code)
		body := strings.TrimSpace(responce.Body.String())
		// Если хотим 0 кафе, то ответ должен быть пустой строкой
		if x.want == 0 {
			assert.Equal(t, "", body)
			continue
		}
		// делим строку по запятым и получаем названия кафе
		parts := strings.Split(body, ",")
		// Проверяем, что count = want
		assert.Equal(t, x.want, len(parts))
	}
}
func TestCafeSearch(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)
	requests := []struct {
		search    string
		wantCount int
	}{
		{search: "фасоль", wantCount: 0},
		{search: "кофе", wantCount: 2},
		{search: "вилка", wantCount: 1},
	}
	for _, x := range requests {
		address := "/cafe?city=moscow&search=" + x.search // ищем по мск
		// делаем запрос
		response := httptest.NewRecorder()
		req := httptest.NewRequest("GET", address, nil)
		// отправляем
		handler.ServeHTTP(response, req)
		// проверяем, что все ок
		require.Equal(t, http.StatusOK, response.Code)
		// вытаскиваем и обезпробеливаем ответ на запрос
		body := strings.TrimSpace(response.Body.String())
		// пустой ответ
		if x.wantCount == 0 {
			assert.Equal(t, "", body)
			continue
		}
		// делим на слайc, разделенный запятыми
		parts := strings.Split(body, ",")
		assert.Equal(t, x.wantCount, len(parts)) // проверяем want == count

		// Проверяем, что в каждом названии есть то, что ищем
		for _, name := range parts {
			// Убираем лишние пробелы
			n := strings.TrimSpace(name)

			// Приводим к одному регистру (нижнему)
			lowerName := strings.ToLower(n)
			lowerSearch := strings.ToLower(x.search)

			// Проверяем, что lowerName содержит lowerSearch
			assert.True(
				t,
				strings.Contains(lowerName, lowerSearch),
				"expected %q to contain %q",
				lowerName,
				lowerSearch,
			)
		}
	}
}
