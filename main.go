package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"
)

// 结构体的定义
type BookingRecord struct {
	ID          int       `json:"id"`
	ProjectName string    `json:"project_name"`
	StartTime   time.Time `json:"start_time"`
	EndTime     time.Time `json:"end_time"`
	Status      string    `json:"status"`
}

type NewBookingRequest struct {
	ProjectName string `json:"project_name"`
	StartTime   string `json:"start_time"`
	EndTime     string `json:"end_time"`
}

type CancelBookingRequest struct {
	ID int `json:"id"`
}

type Response struct {
	Code int         `json:"code"`
	Msg  string      `json:"msg"`
	Data interface{} `json:"data"`
}

// 以下是工具函数
func writeJSON(w http.ResponseWriter, httpStatus int, body any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(httpStatus)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		log.Printf("write json response: %v", err)
	}
}

func OK(w http.ResponseWriter, data any) {
	writeJSON(w, http.StatusOK, Response{
		Code: 200,
		Msg:  "success",
		Data: data,
	})
}

func Fail(w http.ResponseWriter, httpStatus, code int, msg string) {
	writeJSON(w, httpStatus, Response{
		Code: code,
		Msg:  msg,
		Data: nil,
	})
}

func DecodeRequest(r *http.Request) (*NewBookingRequest, error) {
	var req NewBookingRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Printf("decode request: %v", err)
		return nil, err
	}
	return &req, nil
}

// 实际存储预约请求的内存数据结构,可以是map或者slice，这里使用slice
var bookingRecords []BookingRecord

// 由于使用了slice存储预约记录，所以需要一个全局变量来生成唯一的ID
var nextBookingID = 1

// 以下是处理函数
// /health 只要看过直播就会写，低保，至少表示努力解答过
func HealthCheckHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		Fail(w, http.StatusMethodNotAllowed, 405, "请求方法有误")
		return
	}
	fmt.Fprint(w, "Hi! Welcome to Muxi507!")
}

// /bookings 处理预约请求
func AddBookingHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		Fail(w, http.StatusMethodNotAllowed, 405, "请求方法有误")
		return
	}
	req, err := DecodeRequest(r)
	if err != nil {
		Fail(w, http.StatusBadRequest, 400, "请求体解析失败")
		return
	}

	// 验证请求参数
	projectName := req.ProjectName
	if projectName == "" {
		Fail(w, http.StatusBadRequest, 400, "项目名称不能为空")
		return
	}
	start, err := time.Parse(time.RFC3339, req.StartTime)
	if err != nil {
		Fail(w, http.StatusBadRequest, 400, "时间格式应为 RFC3339")
		return
	}
	end, err := time.Parse(time.RFC3339, req.EndTime)
	if err != nil {
		Fail(w, http.StatusBadRequest, 400, "时间格式应为 RFC3339")
		return
	}
	if !end.After(start) {
		Fail(w, http.StatusBadRequest, 400, "开始与结束时间非法")
		return
	}

	//检查预约时间是否在当前时间之后
	if !start.After(time.Now()) {
		Fail(w, http.StatusBadRequest, 400, "预约时间必须在当前时间之后")
		return
	}
	//检查预约时间是否与现有预约冲突，即是否存在记录的开始时间大于等于新预约的结束时间，或者记录的结束时间小于等于新预约的开始时间
	for _, record := range bookingRecords {
		// 使用[start, end)区间：一个预约结束时，下一个预约可以开始。
		if record.Status != "cancelled" && start.Before(record.EndTime) && end.After(record.StartTime) {
			Fail(w, http.StatusConflict, 409, "预约时间与现有预约冲突")
			return
		}
	}

	// 如果没有冲突，则添加预约记录
	record := BookingRecord{
		ID:          nextBookingID,
		ProjectName: projectName,
		StartTime:   start,
		EndTime:     end,
		Status:      "booking",
	}
	nextBookingID++
	bookingRecords = append(bookingRecords, record)

	OK(w, record)
}

func CancelBookingHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		Fail(w, http.StatusMethodNotAllowed, 405, "请求方法有误")
		return
	}
	var req CancelBookingRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		Fail(w, http.StatusBadRequest, 400, "请求体解析失败")
		return
	}
	if req.ID <= 0 {
		Fail(w, http.StatusBadRequest, 400, "预约ID必须为正整数")
		return
	}

	for i := range bookingRecords {
		record := &bookingRecords[i]
		if record.ID != req.ID {
			continue
		}
		// 仅未开始的预约允许取消
		if !time.Now().Before(record.StartTime) {
			Fail(w, http.StatusConflict, 409, "预约已开始或已结束，无法取消")
			return
		}
		// 未开始的预约可以重复取消，状态保持为cancelled。
		record.Status = "cancelled"
		result := *record
		OK(w, result)
		return
	}
	Fail(w, http.StatusNotFound, 404, "预约ID不存在")
}

func newMux() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("/health", HealthCheckHandler)
	mux.HandleFunc("/bookings", AddBookingHandler)
	mux.HandleFunc("/bookings/cancel", CancelBookingHandler)
	return mux
}

func main() {
	log.Println("Muxi507 is listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", newMux()))
}
