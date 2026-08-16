package transport_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/1260124186-cc/habit-pulse-board/internal/service"
	"github.com/1260124186-cc/habit-pulse-board/internal/store"
	"github.com/1260124186-cc/habit-pulse-board/internal/transport"
)

func TestHabitHTTPFlowAndPage(t *testing.T) {
	t.Parallel()
	repository := store.NewMemoryRepository()
	server := transport.NewServer(service.NewHabitService(repository), service.NewDashboardService(repository)).Handler()

	createBody := bytes.NewBufferString(`{"id":"journal","name":"Write journal","tags":["reflection"],"weeklyTarget":4}`)
	createRequest := httptest.NewRequest(http.MethodPost, "/api/habits", createBody)
	createRequest.Header.Set("Content-Type", "application/json")
	createResponse := httptest.NewRecorder()
	server.ServeHTTP(createResponse, createRequest)
	if createResponse.Code != http.StatusCreated {
		t.Fatalf("create status = %d, body = %s", createResponse.Code, createResponse.Body.String())
	}

	checkInRequest := httptest.NewRequest(http.MethodPost, "/api/habits/journal/checkins", bytes.NewBufferString(`{"day":"2026-08-16"}`))
	checkInRequest.Header.Set("Content-Type", "application/json")
	checkInResponse := httptest.NewRecorder()
	server.ServeHTTP(checkInResponse, checkInRequest)
	if checkInResponse.Code != http.StatusCreated {
		t.Fatalf("check-in status = %d, body = %s", checkInResponse.Code, checkInResponse.Body.String())
	}

	duplicateCheckInRequest := httptest.NewRequest(http.MethodPost, "/api/habits/journal/checkins", bytes.NewBufferString(`{"day":"2026-08-16"}`))
	duplicateCheckInRequest.Header.Set("Content-Type", "application/json")
	duplicateCheckInResponse := httptest.NewRecorder()
	server.ServeHTTP(duplicateCheckInResponse, duplicateCheckInRequest)
	if duplicateCheckInResponse.Code != http.StatusConflict {
		t.Fatalf("duplicate check-in status = %d, body = %s", duplicateCheckInResponse.Code, duplicateCheckInResponse.Body.String())
	}
	var duplicateError struct {
		Error string `json:"error"`
	}
	if err := json.Unmarshal(duplicateCheckInResponse.Body.Bytes(), &duplicateError); err != nil {
		t.Fatalf("decode duplicate check-in error: %v", err)
	}
	if duplicateError.Error != store.ErrCheckInExists.Error() {
		t.Fatalf("duplicate check-in error = %q, want %q", duplicateError.Error, store.ErrCheckInExists.Error())
	}

	dashboardResponse := httptest.NewRecorder()
	server.ServeHTTP(dashboardResponse, httptest.NewRequest(http.MethodGet, "/api/dashboard?day=2026-08-16", nil))
	if dashboardResponse.Code != http.StatusOK {
		t.Fatalf("dashboard status = %d", dashboardResponse.Code)
	}
	var dashboard struct {
		Completed int `json:"completed"`
		Total     int `json:"total"`
	}
	if err := json.Unmarshal(dashboardResponse.Body.Bytes(), &dashboard); err != nil {
		t.Fatalf("decode dashboard: %v", err)
	}
	if dashboard.Completed != 1 || dashboard.Total != 1 {
		t.Fatalf("dashboard = %+v, want one completed habit", dashboard)
	}

	pageResponse := httptest.NewRecorder()
	server.ServeHTTP(pageResponse, httptest.NewRequest(http.MethodGet, "/", nil))
	if pageResponse.Code != http.StatusOK || !bytes.Contains(pageResponse.Body.Bytes(), []byte("习惯脉冲看板")) {
		t.Fatalf("page was not served: status=%d body=%q", pageResponse.Code, pageResponse.Body.String())
	}
}
