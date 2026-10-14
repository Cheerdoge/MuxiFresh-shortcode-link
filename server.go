package main

import (
	"encoding/json"
	"log"
	"net/http"
)

type NewCodeRequest struct {
	Code string `json:"code"`
	Url  string `json:"url"`
}

type Response struct {
	Code int         `json:"code"`
	Msg  string      `json:"msg"`
	Data interface{} `json:"data,omitempty"`
}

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
	})
}

func DecodeRequest(r *http.Request) (*NewCodeRequest, error) {
	var req NewCodeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Printf("decode request: %v", err)
		return nil, err
	}
	return &req, nil
}

// 添加新短码 /api
func AddNewCodeHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		Fail(w, http.StatusMethodNotAllowed, 405, "method not allowed")
		return
	}
	req, err := DecodeRequest(r)
	if err != nil {
		Fail(w, http.StatusBadRequest, 400, "bad request")
		return
	}
	msg := AddCode(req.Code, req.Url)
	if msg != "短码添加成功" {
		Fail(w, http.StatusBadRequest, 400, msg)
		return
	}
	OK(w, nil)
}

// 获取所有短码信息 /apilist
func GetAllCodeHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		Fail(w, http.StatusMethodNotAllowed, 405, "method not allowed")
		return
	}
	data := GetAllCodes()
	OK(w, data)
}

// 删除短码 /api-delete?code={code}
func DeleteCodeHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		Fail(w, http.StatusMethodNotAllowed, 405, "method not allowed")
		return
	}
	DeleteCode(r.URL.Query().Get("code"))
	OK(w, nil)
}

// 更新短码 /api-update
func UpdateCodeHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut {
		Fail(w, http.StatusMethodNotAllowed, 405, "method not allowed")
		return
	}
	req, err := DecodeRequest(r)
	if err != nil {
		Fail(w, http.StatusBadRequest, 400, "bad request")
		return
	}
	UpdateKey(req.Code, req.Url)
	OK(w, nil)
}

// 短码跳转 /{code}
func HttpRedirectHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		Fail(w, http.StatusMethodNotAllowed, 405, "method not allowed")
		return
	}
	code := r.PathValue("code")
	c, ok := FindUrlByCode(code)
	if !ok {
		Fail(w, http.StatusNotFound, 404, "code not found")
		return
	}
	UpdateFrequency(code)
	http.Redirect(w, r, c.Url, http.StatusFound)
}
