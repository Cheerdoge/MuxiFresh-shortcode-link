# 01 · JSON 与请求体

> 这篇是给“没怎么用过 JSON”的同学准备的。看完你只需要会两件事：**把请求体变成 Go 结构体**，**把 Go 结构体变回响应体**。

## 为什么需要 JSON

浏览器、Apifox、curl 发来的数据是文本，Go 程序不能直接拿文本当结构体用。JSON 就是一种“双方都看得懂”的文本格式：发送方把结构体编码成 JSON，接收方再解码回结构体。

```text
Go 结构体  --编码-->  JSON 文本  --网络-->  JSON 文本  --解码-->  Go 结构体
```

## JSON 最小语法

```json
{
  "project": "muxi-backend",
  "start": "2026-10-20 14:00",
  "end": "2026-10-20 16:00",
  "count": 3,
  "active": true
}
```

- 数据是“键: 值”对，键和字符串值必须用**双引号**。
- 多个键值对用英文逗号 `,` 分隔。
- 大括号 `{}` 表示对象，中括号 `[]` 表示数组。
- 最后一个键值对后面**不能**加逗号。
- 所有符号都是英文符号，中文逗号 `，` 会直接报错。

值可以是：字符串、数字、布尔值、数组、对象、`null`。

## Go 结构体与 json 标签

```go
type CreateBookingRequest struct {
	Project string `json:"project"`
	Start   string `json:"start"`
	End     string `json:"end"`
}
```

- 结构体字段名首字母必须**大写**，否则 `encoding/json` 看不到它。
- 反引号里的 `json:"project"` 叫**结构体标签**，表示这个字段在 JSON 里叫 `project`。
- 没有标签也能解析，但输出时会用 Go 字段名（`Project`），不符合题目要求，所以每个字段都要写标签。

## 解码：JSON → Go

HTTP 请求体是一个 `io.Reader`，用 `json.NewDecoder` 包一层，再调用 `Decode`：

```go
var req CreateBookingRequest
err := json.NewDecoder(r.Body).Decode(&req)
if err != nil {
	// 请求体不是合法 JSON，返回 400
}
```

两个细节：

- `Decode` 的参数必须是**指针**（`&req`），否则改的是副本。
- 请求体为空时，`Decode` 会返回 `EOF`，也应该当成 400。

骨架里的 `readJSON` 就是把这个过程包一层：

```go
func readJSON(r *http.Request, dst any) error {
	return json.NewDecoder(r.Body).Decode(dst)
}
```

> `any` 是 `interface{}` 的别名，表示“任意类型”。`readJSON` 不关心你传进来的是 `CreateBookingRequest` 还是别的结构体。

## 编码：Go → JSON

```go
w.Header().Set("Content-Type", "application/json; charset=utf-8")
w.WriteHeader(http.StatusOK)
err := json.NewEncoder(w).Encode(resp)
if err != nil {
	// 记录日志；此时响应头已经发出，通常没法再改状态码
}
```

顺序很重要：

1. 先设置 `Content-Type`；
2. 再 `WriteHeader` 写状态码；
3. 最后 `Encode` 写响应体。

`WriteHeader` 只能调用一次。如果先 `Encode`，Go 会自动写一个 200，之后再调用 `WriteHeader(409)` 就不生效了，还会打印 `superfluous response.WriteHeader call`。

## 统一响应信封

本题所有响应都是：

```go
type Response struct {
	Code int    `json:"code"`
	Msg  string `json:"msg"`
	Data any    `json:"data"`
}
```

- `Data` 用 `any`，因为成功时可能是 `Booking`、`ListBookingsData`，失败时是空对象。
- 失败时用 `Data: struct{}{}`，编码出来就是 `{}`。
- 如果 `Data` 是 `nil` 切片，JSON 会变成 `null`；列表接口要返回 `[]`，所以要用 `make([]Booking, 0)`。

骨架里的 `OK` 和 `Fail` 已经写好，你只需要补 `writeJSON`：

```go
func writeJSON(w http.ResponseWriter, status int, resp Response) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(resp); err != nil {
		log.Printf("write json response: %v", err)
	}
}
```

> 注意：`response.go` 里有占位代码。`w.WriteHeader(status)` 可以保留；`_ = json.NewEncoder` 这一行要删掉，换成真正的编码。别只删占位忘了写 `Encode`。

## Content-Type 与 415

创建预约要求请求头是：

```http
Content-Type: application/json
```

骨架里的 `isJSON` 已经帮你判断了：

```go
func isJSON(r *http.Request) bool {
	return strings.HasPrefix(r.Header.Get("Content-Type"), "application/json")
}
```

这样 `application/json; charset=utf-8` 也能通过。不是 JSON 时，handler 返回 415。

> 用 curl 测试时别忘了加 `-H "Content-Type: application/json"`；`curl -d` 默认是表单类型，会被 415 拦住。

## 常见报错

| 现象 | 原因 | 怎么改 |
| --- | --- | --- |
| 解码后字段全是空 | 结构体字段小写，`json` 看不到 | 改成大写开头 |
| 输出字段名是 `Project` 而不是 `project` | 没写 `json` 标签 | 补 `` `json:"project"` `` |
| `json: cannot unmarshal number into Go struct field ...` | JSON 类型和字段类型不一致 | 检查字段类型 |
| `invalid character '，' looking for beginning of object key string` | 用了中文逗号/引号 | 换成英文符号 |
| `unexpected end of JSON input` / `EOF` | 请求体为空或 JSON 没写完 | 检查 body |
| 解码后没有变化 | `Decode` 传了值而不是指针 | 加 `&` |
| `superfluous response.WriteHeader call` | 多次调用 `WriteHeader` | 只调一次，且在 Encode 前 |
| 浏览器/客户端收到乱码 | 没设置 `Content-Type` | 设置 `application/json; charset=utf-8` |
| `data` 是 `null` | 切片是 `nil` | 用 `make([]Booking, 0)` |

## 轮到你

打开 `Muxi507-starter/response.go` 和 `request.go`，补全：

```go
func writeJSON(w http.ResponseWriter, status int, resp Response) {
	// TODO
}

func readJSON(r *http.Request, dst any) error {
	// TODO
}
```

补完后：

1. `go build ./...` 应该没有报错。
2. `go run .` 启动服务。
3. 创建接口要等 02 的 handler 写完才能返回完整 JSON；在那之前，可以先做下面的小练习单独验证编解码。

## 小练习（可选）

把下面这段代码存成 `main.go` 单独跑一次，观察输出：

```go
package main

import (
	"encoding/json"
	"fmt"
)

type User struct {
	ID       int    `json:"id"`
	Username string `json:"username"`
	IsMuxi   bool   `json:"is_muxi"`
}

func main() {
	raw := []byte(`{"id":888,"username":"cheerdoge","is_muxi":true}`)

	var u User
	if err := json.Unmarshal(raw, &u); err != nil {
		fmt.Println("解码失败:", err)
		return
	}
	fmt.Printf("%+v\n", u)

	out, err := json.Marshal(u)
	if err != nil {
		fmt.Println("编码失败:", err)
		return
	}
	fmt.Println(string(out))
}
```

你能把 `Username` 改成小写 `username`，看看输出有什么变化吗？
