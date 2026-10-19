package main

import (
	"encoding/json"
	"net/http"
)

// Response 是所有 JSON 接口统一的响应信封。
type Response struct {
	Code int    `json:"code"`
	Msg  string `json:"msg"`
	Data any    `json:"data"`
}

// writeJSON 负责把 resp 以 JSON 写回客户端。
//
// TODO(考生): 按 docs/01 和 docs/02 的说明补全这个函数：
//  1. 设置响应头 Content-Type 为 application/json; charset=utf-8
//  2. 写入 HTTP 状态码 status
//  3. 用 json.NewEncoder(w) 把 resp 编码到响应体
//
// 提示：Header 要在 WriteHeader 之前设置；WriteHeader 只能调用一次。
func writeJSON(w http.ResponseWriter, status int, resp Response) {
	// 下面只是占位：现在会返回空响应体，但至少状态码是对的。
	// TODO: 保留 WriteHeader，补上 Content-Type，并用 json.NewEncoder 编码 resp。
	w.WriteHeader(status)
	_ = json.NewEncoder // TODO: 用真正的编码替换这一行
}

// OK 返回一个成功响应。
func OK(w http.ResponseWriter, msg string, data any) {
	writeJSON(w, http.StatusOK, Response{Code: 200, Msg: msg, Data: data})
}

// Fail 返回一个失败响应。data 用空对象，保证响应体里始终有 data 字段。
func Fail(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, Response{Code: status, Msg: msg, Data: struct{}{}})
}
