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

func TestSetTargetReturnsAndPersistsUpdatedHabit(t *testing.T) {
	t.Parallel()
	repository := store.NewMemoryRepository()
	server := transport.NewServer(service.NewHabitService(repository), service.NewDashboardService(repository)).Handler()

	createRequest := httptest.NewRequest(http.MethodPost, "/api/habits", bytes.NewBufferString(`{"id":"stretch","name":"Stretch","weeklyTarget":3}`))
	createRequest.Header.Set("Content-Type", "application/json")
	createResponse := httptest.NewRecorder()
	server.ServeHTTP(createResponse, createRequest)
	if createResponse.Code != http.StatusCreated {
		t.Fatalf("create status = %d, body = %s", createResponse.Code, createResponse.Body.String())
	}

	targetRequest := httptest.NewRequest(http.MethodPut, "/api/habits/stretch/target", bytes.NewBufferString(`{"weeklyTarget":6}`))
	targetRequest.Header.Set("Content-Type", "application/json")
	targetResponse := httptest.NewRecorder()
	server.ServeHTTP(targetResponse, targetRequest)
	if targetResponse.Code != http.StatusOK {
		t.Fatalf("target update status = %d, body = %s", targetResponse.Code, targetResponse.Body.String())
	}

	var updated struct {
		WeeklyTarget int `json:"weeklyTarget"`
	}
	if err := json.Unmarshal(targetResponse.Body.Bytes(), &updated); err != nil {
		t.Fatalf("decode updated habit: %v", err)
	}
	if updated.WeeklyTarget != 6 {
		t.Fatalf("returned weekly target = %d, want 6", updated.WeeklyTarget)
	}

	dashboardResponse := httptest.NewRecorder()
	server.ServeHTTP(dashboardResponse, httptest.NewRequest(http.MethodGet, "/api/dashboard?day=2026-08-16", nil))
	if dashboardResponse.Code != http.StatusOK {
		t.Fatalf("dashboard status = %d, body = %s", dashboardResponse.Code, dashboardResponse.Body.String())
	}

	var dashboard struct {
		Habits []struct {
			WeeklyTarget int `json:"weeklyTarget"`
		} `json:"habits"`
	}
	if err := json.Unmarshal(dashboardResponse.Body.Bytes(), &dashboard); err != nil {
		t.Fatalf("decode dashboard: %v", err)
	}
	if len(dashboard.Habits) != 1 || dashboard.Habits[0].WeeklyTarget != 6 {
		t.Fatalf("dashboard habits = %+v, want one habit with weekly target 6", dashboard.Habits)
	}
}
