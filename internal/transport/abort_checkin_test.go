package transport_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/1260124186-cc/habit-pulse-board/internal/service"
	"github.com/1260124186-cc/habit-pulse-board/internal/store"
	"github.com/1260124186-cc/habit-pulse-board/internal/transport"
)

// TestAbortedCheckInDoesNotPersist 通过真实 HTTP server 复现并验证修复：
// 客户端发完请求即断开连接（模拟浏览器取消/超时），看板不应出现该打卡记录。
//
// 背景：Go HTTP server 对客户端断开的取消感知滞后于副作用写入，
// 写错误又被 ResponseWriter 吞掉，故单纯 ctx.Err() 检查无法拦截。
// 修复策略：写响应并 Flush 后等一个宽限，若 ctx 取消则回滚写入。
func TestAbortedCheckInDoesNotPersist(t *testing.T) {
	t.Parallel()
	repository := store.NewMemoryRepository()
	habits := service.NewHabitService(repository)
	dashboard := service.NewDashboardService(repository)
	server := transport.NewServer(habits, dashboard).Handler()

	ts := httptest.NewServer(server)
	defer ts.Close()

	// 先正常创建习惯。
	createBody := bytes.NewBufferString(`{"id":"journal","name":"Write journal","weeklyTarget":4}`)
	createReq, _ := http.NewRequest(http.MethodPost, ts.URL+"/api/habits", createBody)
	createReq.Header.Set("Content-Type", "application/json")
	createResp, err := http.DefaultClient.Do(createReq)
	if err != nil {
		t.Fatalf("create habit: %v", err)
	}
	createResp.Body.Close()

	// 用裸 TCP 发完请求即关闭，模拟客户端在请求发出后立刻取消。
	conn, err := net.Dial("tcp", ts.Listener.Addr().String())
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	body := `{"day":"2026-08-16"}`
	if _, err := conn.Write([]byte("POST /api/habits/journal/checkins HTTP/1.1\r\nHost: example\r\nContent-Type: application/json\r\nContent-Length: " + fmt.Sprint(len(body)) + "\r\n\r\n" + body)); err != nil {
		t.Fatalf("write request: %v", err)
	}
	conn.Close() // 客户端立即放弃

	// 轮询看板，等待回滚完成（abandonGrace 5ms + 往返）。
	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) {
		if fetchDashboard(t, ts.URL).Completed == 0 {
			return
		}
		time.Sleep(2 * time.Millisecond)
	}
	t.Fatalf("canceled check-in persisted after waiting: completed = %d, want 0", fetchDashboard(t, ts.URL).Completed)
}

// TestNormalCheckInPersists 验证正常打卡流程不受修复影响：客户端正常接收响应，
// 打卡应保留在看板里。
func TestNormalCheckInPersists(t *testing.T) {
	t.Parallel()
	repository := store.NewMemoryRepository()
	habits := service.NewHabitService(repository)
	dashboard := service.NewDashboardService(repository)
	server := transport.NewServer(habits, dashboard).Handler()

	ts := httptest.NewServer(server)
	defer ts.Close()

	createBody := bytes.NewBufferString(`{"id":"journal","name":"Write journal","weeklyTarget":4}`)
	createReq, _ := http.NewRequest(http.MethodPost, ts.URL+"/api/habits", createBody)
	createReq.Header.Set("Content-Type", "application/json")
	createResp, err := http.DefaultClient.Do(createReq)
	if err != nil {
		t.Fatalf("create habit: %v", err)
	}
	createResp.Body.Close()

	checkBody := bytes.NewBufferString(`{"day":"2026-08-16"}`)
	checkReq, _ := http.NewRequest(http.MethodPost, ts.URL+"/api/habits/journal/checkins", checkBody)
	checkReq.Header.Set("Content-Type", "application/json")
	checkResp, err := http.DefaultClient.Do(checkReq)
	if err != nil {
		t.Fatalf("check in: %v", err)
	}
	defer checkResp.Body.Close()
	if checkResp.StatusCode != http.StatusCreated {
		t.Fatalf("check-in status = %d, want 201", checkResp.StatusCode)
	}

	// 正常请求的 ctx 在 abandonGrace 内不会取消，写入保留。
	time.Sleep(20 * time.Millisecond)
	if report := fetchDashboard(t, ts.URL); report.Completed != 1 {
		t.Fatalf("normal check-in not persisted: completed = %d, want 1", report.Completed)
	}
}

func fetchDashboard(t *testing.T, baseURL string) struct {
	Completed int `json:"completed"`
} {
	t.Helper()
	resp, err := http.Get(baseURL + "/api/dashboard?day=2026-08-16")
	if err != nil {
		t.Fatalf("dashboard: %v", err)
	}
	defer resp.Body.Close()
	var report struct {
		Completed int `json:"completed"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&report); err != nil {
		t.Fatalf("decode dashboard: %v", err)
	}
	return report
}

