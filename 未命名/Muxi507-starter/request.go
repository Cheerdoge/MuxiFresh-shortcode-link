package main

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
)

// isJSON 判断请求的 Content-Type 是不是 application/json。
// 允许带 charset，例如 application/json; charset=utf-8。
func isJSON(r *http.Request) bool {
	return strings.HasPrefix(r.Header.Get("Content-Type"), "application/json")
}

// readJSON 把请求体里的 JSON 解码到 dst 指向的变量。
//
// TODO(考生): 按 docs/01 的说明补全这个函数：
//   - 使用 json.NewDecoder(r.Body).Decode(dst)
//   - 把 Decode 返回的错误原样返回给调用方
//
// 提示：dst 需要传指针，例如 readJSON(r, &req)。
func readJSON(r *http.Request, dst any) error {
	_ = json.NewDecoder // TODO: 删除这一行占位，换成真正的解码实现
	return errors.New("readJSON 尚未实现：请阅读 docs/01-JSON与请求体.md")
}
