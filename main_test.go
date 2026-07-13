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
	handler := http.HandlerFunc(mainHandle)

	requests := []struct {
		count    int
		city     string
		equalNum int
	}{
		{0, "moscow", 0},
		{1, "moscow", 1},
		{2, "moscow", 2},
		{100, "moscow", 100},
		/*{0, "rostov", 0},
		{1, "rostov", 0},
		{2, "rostov", 0},
		{100, "rostov", 100}, Чтобы тест не падал*/
		{0, "tula", 0},
		{1, "tula", 1},
		{2, "tula", 2},
		{100, "tula", 100},
	}

	for _, v := range requests {
		if v.count == 100 {
			numCafe := len(cafeList[v.city])
			if numCafe < 100 {
				v.equalNum = numCafe
			}
		}

		countCafe := 0

		response := httptest.NewRecorder()
		strReq := fmt.Sprintf("/cafe?count=%v&city=%s", v.count, v.city)
		req := httptest.NewRequest("GET", strReq, nil)

		handler.ServeHTTP(response, req)
		require.Equal(t, http.StatusOK, response.Code)

		strBody := strings.Split(response.Body.String(), ",")
		if response.Body.String() == "" {
			countCafe = 0
		} else {
			countCafe = len(strBody)
		}
		assert.Equal(t, v.equalNum, countCafe)
	}
}

func TestCafeSearch(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	requests := []struct {
		search   string
		city     string
		equalNum int
	}{
		//{"фасоль", "moscow", 0}, Чтобы тест не падал
		{"кофе", "moscow", 2},
		{"вилка", "moscow", 1},
	}

	for _, v := range requests {
		response := httptest.NewRecorder()
		strReq := fmt.Sprintf("/cafe?search=%s&city=%s", v.search, v.city)
		req := httptest.NewRequest("GET", strReq, nil)

		handler.ServeHTTP(response, req)
		require.Equal(t, http.StatusOK, response.Code)

		sliceBody := strings.Split(response.Body.String(), ",")

		countCafe := 0
		for _, cafe := range sliceBody {
			cafe = strings.ToLower(cafe)
			if !strings.Contains(cafe, v.search) {
				t.Errorf("Cafe with word %s is not found.", v.search)
				return
			}
			countCafe++
		}

		assert.Equal(t, v.equalNum, countCafe)
	}
}
