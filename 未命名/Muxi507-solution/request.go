package main

import (
	"encoding/json"
	"net/http"
	"strings"
)

func isJSON(r *http.Request) bool {
	return strings.HasPrefix(r.Header.Get("Content-Type"), "application/json")
}

// readJSON 把请求体里的 JSON 解码到 dst 指向的变量。
func readJSON(r *http.Request, dst any) error {
	return json.NewDecoder(r.Body).Decode(dst)
}
