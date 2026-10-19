package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// 基础题解未处理并发访问，测试按顺序执行，不使用t.Parallel或并发请求。
func resetBookings(t *testing.T) {
	t.Helper()
	bookingRecords = nil
	nextBookingID = 1
}

func request(method, path, body string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	newMux().ServeHTTP(w, httptest.NewRequest(method, path, strings.NewReader(body)))
	return w
}

func bookingBody(start, end time.Time) string {
	return fmt.Sprintf(`{"project_name":"test","start_time":%q,"end_time":%q}`,
		start.Format(time.RFC3339), end.Format(time.RFC3339))
}

func readRecord(t *testing.T, w *httptest.ResponseRecorder) BookingRecord {
	t.Helper()
	var body struct {
		Data BookingRecord `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	return body.Data
}

func TestHealthAndMethods(t *testing.T) {
	w := request(http.MethodGet, "/health", "")
	if w.Code != http.StatusOK || w.Body.String() != "Hi! Welcome to Muxi507!" {
		t.Fatalf("unexpected health response: %d %q", w.Code, w.Body.String())
	}
	for _, path := range []string{"/health", "/bookings", "/bookings/cancel"} {
		if w := request(http.MethodDelete, path, ""); w.Code != http.StatusMethodNotAllowed {
			t.Errorf("%s returned %d", path, w.Code)
		}
	}
}

func TestBookingOverlap(t *testing.T) {
	base := time.Date(2030, 1, 1, 14, 0, 0, 0, time.UTC)
	for _, tc := range []struct {
		name       string
		from, to   time.Duration
		wantStatus int
	}{
		{"same", 0, 2 * time.Hour, 409},
		{"inside", 30 * time.Minute, time.Hour, 409},
		{"contains", -time.Hour, 3 * time.Hour, 409},
		{"overlaps left", -time.Hour, time.Hour, 409},
		{"overlaps right", time.Hour, 3 * time.Hour, 409},
		{"adjacent before", -time.Hour, 0, 200},
		{"adjacent after", 2 * time.Hour, 3 * time.Hour, 200},
		{"empty interval", time.Hour, time.Hour, 400},
		{"reversed", time.Hour, 0, 400},
	} {
		t.Run(tc.name, func(t *testing.T) {
			resetBookings(t)
			w := request("POST", "/bookings", bookingBody(base, base.Add(2*time.Hour)))
			if w.Code != 200 {
				t.Fatal(w.Body.String())
			}
			record := readRecord(t, w)
			if record.ID != 1 || record.Status != "booking" {
				t.Fatalf("unexpected record: %+v", record)
			}
			w = request("POST", "/bookings", bookingBody(base.Add(tc.from), base.Add(tc.to)))
			if w.Code != tc.wantStatus {
				t.Fatalf("got %d, want %d: %s", w.Code, tc.wantStatus, w.Body.String())
			}
		})
	}
}

func TestCancelAndRebook(t *testing.T) {
	resetBookings(t)
	start := time.Now().Add(24 * time.Hour).Truncate(time.Second)
	body := bookingBody(start, start.Add(time.Hour))
	if w := request("POST", "/bookings", body); w.Code != 200 {
		t.Fatal(w.Body.String())
	}
	for range 2 {
		w := request("POST", "/bookings/cancel", `{"id":1}`)
		if w.Code != 200 || readRecord(t, w).Status != "cancelled" {
			t.Fatalf("cancel failed: %d %s", w.Code, w.Body.String())
		}
	}
	w := request("POST", "/bookings", body)
	if w.Code != 200 || readRecord(t, w).ID != 2 {
		t.Fatalf("rebooking failed: %d %s", w.Code, w.Body.String())
	}
	if w := request("POST", "/bookings/cancel", `{"id":999}`); w.Code != 404 {
		t.Fatalf("unknown id returned %d", w.Code)
	}
}

func TestCancelStartedOrEnded(t *testing.T) {
	for _, tc := range []struct {
		name     string
		from, to time.Duration
	}{
		{"start reached", 0, time.Hour},
		{"in use", -time.Hour, time.Hour},
		{"end reached", -time.Hour, 0},
		{"ended", -2 * time.Hour, -time.Hour},
	} {
		t.Run(tc.name, func(t *testing.T) {
			resetBookings(t)
			now := time.Now().Truncate(time.Second)
			w := request("POST", "/bookings", bookingBody(now.Add(tc.from), now.Add(tc.to)))
			if w.Code != 200 {
				t.Fatal(w.Body.String())
			}
			w = request("POST", "/bookings/cancel", `{"id":1}`)
			if w.Code != 409 {
				t.Fatalf("cancellation returned %d, want 409", w.Code)
			}
			if bookingRecords[0].Status != "booking" {
				t.Fatal("failed cancellation changed status")
			}
		})
	}
}

func TestInvalidRequests(t *testing.T) {
	resetBookings(t)
	for _, tc := range []struct{ path, body string }{
		{"/bookings", "{"},
		{"/bookings", `{"project_name":" "}`},
		{"/bookings", `{"project_name":"test","start_time":"bad"}`},
		{"/bookings", `{"project_name":"test","start_time":"2030-01-01T14:00:00Z","end_time":"bad"}`},
		{"/bookings/cancel", "{"},
		{"/bookings/cancel", `{"id":0}`},
		{"/bookings/cancel", `{"id":-1}`},
	} {
		if w := request("POST", tc.path, tc.body); w.Code != 400 {
			t.Errorf("%s %s returned %d", tc.path, tc.body, w.Code)
		}
	}
}

func TestSequentialBookings(t *testing.T) {
	resetBookings(t)
	base := time.Now().Add(24 * time.Hour).Truncate(time.Second)
	for i := range 20 {
		start := base.Add(time.Duration(i) * time.Hour)
		body := bookingBody(start, start.Add(time.Hour))
		w := request("POST", "/bookings", body)
		if w.Code != 200 {
			t.Fatalf("booking %d failed: %d %s", i+1, w.Code, w.Body.String())
		}
		if record := readRecord(t, w); record.ID != i+1 {
			t.Fatalf("got id %d, want %d", record.ID, i+1)
		}
		// 顺序重复提交相同时间段，应当失败且不消耗新的ID。
		if w := request("POST", "/bookings", body); w.Code != 409 {
			t.Fatalf("duplicate booking returned %d", w.Code)
		}
	}
	if len(bookingRecords) != 20 {
		t.Fatalf("got %d records, want 20", len(bookingRecords))
	}
}
