# 02 · HTTP 与路由

> 你只需要知道：请求怎么进来、handler 怎么拿到参数、响应怎么发出去。

## 一个请求发生了什么

```text
客户端（curl / Apifox / PowerShell）
        |
        |  POST /api/bookings
        |  Content-Type: application/json
        |  {"project":"muxi-backend", ...}
        v
Go 服务（http.Server）
        |
        |  路由匹配 -> 调用 handleCreateBooking
        v
handler(w http.ResponseWriter, r *http.Request)
        |
        |  读 r，写 w
        v
客户端收到 JSON / 状态码
```

- `*http.Request`：请求，能读方法、路径、请求头、请求体。
- `http.ResponseWriter`：响应，能设置响应头、写状态码、写响应体。
- `handler` 就是 `func(w http.ResponseWriter, r *http.Request)`。

## 最小的 hello server

```go
package main

import (
	"fmt"
	"net/http"
)

func main() {
	http.HandleFunc("/hello", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "hello")
	})
	http.ListenAndServe(":8080", nil)
}
```

本题的骨架用的是更明确的 `ServeMux`：

```go
mux := http.NewServeMux()
mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("ok"))
})
mux.HandleFunc("POST /api/bookings", handleCreateBooking)
mux.HandleFunc("GET /api/bookings", handleListBookings)
mux.HandleFunc("POST /api/bookings/{id}/checkin", handleCheckin)
mux.HandleFunc("POST /api/bookings/{id}/finish", handleFinish)
mux.HandleFunc("POST /api/bookings/{id}/cancel", handleCancel)

http.ListenAndServe(":8080", mux)
```

## Go 1.22 的路由模式

从 Go 1.22 开始，`ServeMux` 的模式可以写成 `方法 路径`：

```go
mux.HandleFunc("POST /api/bookings", handleCreateBooking)
```

- 方法不匹配时，标准库会自动返回 **405**，不需要你手写。
- 路径里的 `{id}` 是**路径参数**，可以匹配任意一段：

```go
mux.HandleFunc("POST /api/bookings/{id}/cancel", handleCancel)
```

访问 `/api/bookings/3/cancel` 时，`{id}` 就是 `"3"`。

## 取路径参数

```go
idStr := r.PathValue("id") // "3"
```

骨架里的 `idFromPath` 已经帮你转成整数并校验：

```go
func idFromPath(r *http.Request) (int, error) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id <= 0 {
		return 0, errors.New("预约 ID 格式错误")
	}
	return id, nil
}
```

handler 里这样用：

```go
id, err := idFromPath(r)
if err != nil {
	Fail(w, http.StatusBadRequest, err.Error())
	return
}
```

## 状态码

| 场景 | HTTP 状态码 |
| --- | --- |
| 成功 | 200 |
| 参数错误、时间格式错误、签到时间不对 | 400 |
| 预约不存在 | 404 |
| 方法不允许（GET 调 POST 接口等） | 405（标准库自动） |
| 时段冲突、状态不允许 | 409 |
| Content-Type 不是 JSON | 415 |
| 服务器内部错误 | 500 |

本题要求 **HTTP 状态码和响应体里的 `code` 一致**。例如冲突时：

```http
HTTP/1.1 409 Conflict
Content-Type: application/json; charset=utf-8

{"code":409,"msg":"该时段已被「muxi-frontend」占用","data":{}}
```

## 统一响应

成功：

```go
OK(w, "预约成功", booking)
```

失败：

```go
Fail(w, http.StatusConflict, "该时段已被「muxi-frontend」占用")
```

`OK` / `Fail` 内部调用 `writeJSON`，把 `Response` 编码出去。你只需要保证 `writeJSON` 正确。

## 创建预约的 handler 流程

```text
1. Content-Type 不是 JSON        -> 415
2. 请求体解码失败                -> 400
3. 字段校验失败                  -> 400
4. 和已有预约时间冲突            -> 409
5. 保存成功                      -> 200 + 预约数据
```

伪代码：

```go
func handleCreateBooking(w http.ResponseWriter, r *http.Request) {
	// 1
	if !isJSON(r) {
		Fail(w, http.StatusUnsupportedMediaType, "请求体必须是 application/json")
		return
	}

	// 2
	var req CreateBookingRequest
	if err := readJSON(r, &req); err != nil {
		Fail(w, http.StatusBadRequest, "请求体解析失败")
		return
	}

	// 3
	b, err := validateCreateRequest(req)
	if err != nil {
		Fail(w, http.StatusBadRequest, err.Error())
		return
	}

	// 4
	start, _ := parseTime(b.Start)
	end, _ := parseTime(b.End)
	if other, ok := findConflict(start, end); ok {
		Fail(w, http.StatusConflict, "该时段已被「"+other.Project+"」占用")
		return
	}

	// 5
	b = addBooking(b)
	OK(w, "预约成功", b)
}
```

> 这段是完整流程，建议先理解每一步，再自己敲一遍。直接抄也能跑，但改的时候容易不知道改哪。

## 用 PowerShell 发请求

```powershell
$body = @{
    project = "muxi-backend"
    start   = "2026-10-20 14:00"
    end     = "2026-10-20 16:00"
} | ConvertTo-Json

Invoke-RestMethod -Method Post -Uri "http://localhost:8080/api/bookings" `
    -ContentType "application/json" -Body $body
```

看状态码和原始响应：

```powershell
try {
    Invoke-RestMethod -Method Post -Uri "http://localhost:8080/api/bookings" `
        -ContentType "application/json" -Body $body
} catch {
    $_.Exception.Response.StatusCode.value__
    $_.ErrorDetails.Message
}
```

## 用 curl 发请求

```bash
curl -i -X POST http://localhost:8080/api/bookings \
  -H "Content-Type: application/json" \
  -d '{"project":"muxi-backend","start":"2026-10-20 14:00","end":"2026-10-20 16:00"}'
```

Windows 的 PowerShell 里引号容易出问题，推荐用上面的 `Invoke-RestMethod`，或者用 Git Bash。

## 轮到你

1. 跑通 `GET /health`。
2. 补 `writeJSON` 和 `readJSON`。
3. 按上面的流程补 `handleCreateBooking`，先只做正常路径，确认能返回 200。
4. 再补 415、400、409 分支。

## 小提醒

- `w.WriteHeader` 之后不能再改状态码。
- 返回 JSON 前记得设置 `Content-Type`。
- handler 里每个失败分支都要 `return`，否则会继续往下执行。
- 405 是标准库自动返回的，不用自己写；但如果你自己写了方法判断，也可以。
