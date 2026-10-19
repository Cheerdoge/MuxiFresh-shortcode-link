package main

import (
	"errors"
	"net/http"
	"strconv"
)

// idFromPath 从路径参数 {id} 中取出预约编号。
func idFromPath(r *http.Request) (int, error) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id <= 0 {
		return 0, errors.New("预约 ID 格式错误")
	}
	return id, nil
}
