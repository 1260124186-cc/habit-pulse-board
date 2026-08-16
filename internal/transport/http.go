package transport

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/1260124186-cc/habit-pulse-board/internal/domain"
	"github.com/1260124186-cc/habit-pulse-board/internal/service"
	"github.com/1260124186-cc/habit-pulse-board/internal/store"
)

// abandonGrace 是写入打卡后、等待客户端取消信号到达的宽限时间。
// Go HTTP server 对客户端断开的感知滞后于副作用写入，写响应并 Flush 后，
// 断开的连接会在该宽限内令 r.Context() 取消；正常连接不会，故不误伤。
const abandonGrace = 5 * time.Millisecond

type Server struct {
	habits    *service.HabitService
	dashboard *service.DashboardService
}

func NewServer(habits *service.HabitService, dashboard *service.DashboardService) *Server {
	return &Server{habits: habits, dashboard: dashboard}
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /", s.handleIndex)
	mux.HandleFunc("GET /health", s.handleHealth)
	mux.HandleFunc("GET /api/habits", s.handleListHabits)
	mux.HandleFunc("POST /api/habits", s.handleCreateHabit)
	mux.HandleFunc("POST /api/habits/{id}/checkins", s.handleCheckIn)
	mux.HandleFunc("PUT /api/habits/{id}/target", s.handleSetTarget)
	mux.HandleFunc("GET /api/dashboard", s.handleDashboard)
	return mux
}

func (s *Server) handleIndex(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write(indexPage)
}

func (s *Server) handleHealth(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) handleListHabits(w http.ResponseWriter, r *http.Request) {
	habits, err := s.habits.List(r.Context())
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, habits)
}

func (s *Server) handleCreateHabit(w http.ResponseWriter, r *http.Request) {
	var input struct {
		ID           string   `json:"id"`
		Name         string   `json:"name"`
		Tags         []string `json:"tags"`
		WeeklyTarget int      `json:"weeklyTarget"`
	}
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON body"})
		return
	}
	habit, err := s.habits.Create(r.Context(), input.ID, input.Name, input.Tags, input.WeeklyTarget)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, habit)
}

func (s *Server) handleCheckIn(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Day  string `json:"day"`
		Note string `json:"note"`
	}
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON body"})
		return
	}
	checkIn, err := s.habits.CheckIn(r.Context(), r.PathValue("id"), input.Day, input.Note)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, checkIn)
	// 客户端可能在副作用写入后才取消请求，而 Go server 对断开的感知滞后，
	// 此时 ctx 仍为 nil、写错误被吞。写响应并 Flush 后再等一个宽限，
	// 若连接已断，ctx 会在此期间取消，则回滚刚写入的打卡，使放弃的操作不留痕。
	if !clientReceivedResponse(w, r) {
		_ = s.habits.RevertCheckIn(context.Background(), checkIn.HabitID, checkIn.Day)
	}
}

// clientReceivedResponse 写响应并 Flush 后，等待客户端取消信号是否到达。
// 返回 false 表示客户端未确认接收（已取消），调用方应回滚副作用。
func clientReceivedResponse(w http.ResponseWriter, r *http.Request) bool {
	if flusher, ok := w.(http.Flusher); ok {
		flusher.Flush()
	}
	select {
	case <-r.Context().Done():
		return false
	case <-time.After(abandonGrace):
		return true
	}
}

func (s *Server) handleSetTarget(w http.ResponseWriter, r *http.Request) {
	var input struct {
		WeeklyTarget int `json:"weeklyTarget"`
	}
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON body"})
		return
	}
	habit, err := s.habits.SetWeeklyTarget(r.Context(), r.PathValue("id"), input.WeeklyTarget)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, habit)
}

func (s *Server) handleDashboard(w http.ResponseWriter, r *http.Request) {
	day := strings.TrimSpace(r.URL.Query().Get("day"))
	report, err := s.dashboard.Build(r.Context(), day)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, report)
}

func writeError(w http.ResponseWriter, err error) {
	status := http.StatusInternalServerError
	switch {
	case errors.Is(err, domain.ErrInvalidHabit), errors.Is(err, domain.ErrInvalidTag), errors.Is(err, domain.ErrInvalidCheckIn):
		status = http.StatusBadRequest
	case errors.Is(err, store.ErrHabitExists), errors.Is(err, store.ErrCheckInExists):
		status = http.StatusConflict
	case service.IsNotFound(err):
		status = http.StatusNotFound
	case errors.Is(err, context.Canceled), errors.Is(err, context.DeadlineExceeded):
		status = http.StatusRequestTimeout
	}
	writeJSON(w, status, map[string]string{"error": err.Error()})
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
