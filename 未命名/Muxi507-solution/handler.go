package main

import (
	"log"
	"net/http"
	"time"
)

// handleCreateBooking 处理 POST /api/bookings。
func handleCreateBooking(w http.ResponseWriter, r *http.Request) {
	if !isJSON(r) {
		Fail(w, http.StatusUnsupportedMediaType, "请求体必须是 application/json")
		return
	}

	var req CreateBookingRequest
	if err := readJSON(r, &req); err != nil {
		Fail(w, http.StatusBadRequest, "请求体解析失败")
		return
	}

	b, err := validateCreateRequest(req)
	if err != nil {
		Fail(w, http.StatusBadRequest, err.Error())
		return
	}

	start, _ := parseTime(b.Start)
	end, _ := parseTime(b.End)
	if other, ok := findConflict(start, end); ok {
		Fail(w, http.StatusConflict, "该时段已被「"+other.Project+"」占用")
		return
	}

	b = addBooking(b)
	log.Printf("create booking #%d %s %s-%s", b.ID, b.Project, b.Start, b.End)
	OK(w, "预约成功", b)
}

// handleListBookings 处理 GET /api/bookings。
func handleListBookings(w http.ResponseWriter, r *http.Request) {
	list := listBookings()
	OK(w, "查询成功", ListBookingsData{Total: len(list), Bookings: list})
}

// handleCheckin 处理 POST /api/bookings/{id}/checkin。
func handleCheckin(w http.ResponseWriter, r *http.Request) {
	id, err := idFromPath(r)
	if err != nil {
		Fail(w, http.StatusBadRequest, err.Error())
		return
	}

	b, ok := getBooking(id)
	if !ok {
		Fail(w, http.StatusNotFound, "预约不存在")
		return
	}
	if b.Status != StatusBooking {
		Fail(w, http.StatusConflict, "当前状态不允许签到")
		return
	}

	start, _ := parseTime(b.Start)
	end, _ := parseTime(b.End)
	now := time.Now()
	if now.Before(start.Add(-15 * time.Minute)) {
		Fail(w, http.StatusBadRequest, "还未到签到时间")
		return
	}
	if !now.Before(end) {
		Fail(w, http.StatusBadRequest, "预约已结束，无法签到")
		return
	}

	b.Status = StatusInUse
	updateBooking(b)
	log.Printf("checkin booking #%d", b.ID)
	OK(w, "签到成功，507 现在归你了", b)
}

// handleFinish 处理 POST /api/bookings/{id}/finish。
func handleFinish(w http.ResponseWriter, r *http.Request) {
	id, err := idFromPath(r)
	if err != nil {
		Fail(w, http.StatusBadRequest, err.Error())
		return
	}

	b, ok := getBooking(id)
	if !ok {
		Fail(w, http.StatusNotFound, "预约不存在")
		return
	}
	if b.Status != StatusInUse {
		Fail(w, http.StatusConflict, "当前状态不允许结束")
		return
	}

	b.Status = StatusDone
	updateBooking(b)
	log.Printf("finish booking #%d", b.ID)
	OK(w, "结束成功，507 已释放", b)
}

// handleCancel 处理 POST /api/bookings/{id}/cancel。
func handleCancel(w http.ResponseWriter, r *http.Request) {
	id, err := idFromPath(r)
	if err != nil {
		Fail(w, http.StatusBadRequest, err.Error())
		return
	}

	b, ok := getBooking(id)
	if !ok {
		Fail(w, http.StatusNotFound, "预约不存在")
		return
	}
	if b.Status != StatusBooking {
		Fail(w, http.StatusConflict, "当前状态不允许取消")
		return
	}

	b.Status = StatusCancelled
	updateBooking(b)
	log.Printf("cancel booking #%d", b.ID)
	OK(w, "取消成功", b)
}

// handleGetBooking 处理 GET /api/bookings/{id}（加分项）。
func handleGetBooking(w http.ResponseWriter, r *http.Request) {
	id, err := idFromPath(r)
	if err != nil {
		Fail(w, http.StatusBadRequest, err.Error())
		return
	}

	b, ok := getBooking(id)
	if !ok {
		Fail(w, http.StatusNotFound, "预约不存在")
		return
	}
	OK(w, "查询成功", b)
}
