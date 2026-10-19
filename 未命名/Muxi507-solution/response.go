package main

import (
	"encoding/json"
	"log"
	"net/http"
)

// Response 是所有 JSON 接口统一的响应信封。
type Response struct {
	Code int    `json:"code"`
	Msg  string `json:"msg"`
	Data any    `json:"data"`
}

// writeJSON 把 resp 以 JSON 写回客户端。
func writeJSON(w http.ResponseWriter, status int, resp Response) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(resp); err != nil {
		log.Printf("write json response: %v", err)
	}
}

// OK 返回一个成功响应。
func OK(w http.ResponseWriter, msg string, data any) {
	writeJSON(w, http.StatusOK, Response{Code: 200, Msg: msg, Data: data})
}

// Fail 返回一个失败响应。
func Fail(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, Response{Code: status, Msg: msg, Data: struct{}{}})
}
