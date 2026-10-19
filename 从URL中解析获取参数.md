访问网站时，偶尔会见到网址中有像这样一段`?id=1`、`?q=xxx`，在定义上被称作`query`或URL访问参数
它的用途有很多，常见的即浏览器搜索，会在URL中有一段`q=你搜索的内容`，不难发现，可以通过URL参数在URL中传递信息
URL 参数有两种常见形态：一种是跟在 `?` 后面的**查询参数**（如 `?q=go&page=1`），另一种是直接嵌入路径中的**路径参数**（如 `/r/go123` 中的 `go123`），二者在go中的获取方式不同

# 如何使用GO获取URL参数
首先需要导入`net/http`包，Go 的 `*http.Request` 对象携带了完整的请求信息，查询参数从 `r.URL` 中取，路径参数则依赖路由器的注册方式来提取
## 查询参数：`r.URL.Query().Get()`
查询参数位于 URL 的 `?` 之后，形如 `?q=golang&page=2`，`r.URL.Query()` 返回一个 `url.Values` 类型，它本质上是 `map[string][]string`，同一个键可以对应多个值
获取单个值时，使用 `Get(key)`：
```go
func searchHandler(w http.ResponseWriter, r *http.Request) {
    q := r.URL.Query().Get("q")       // 获取 q 的值，不存在时返回空字符串 ""
    page := r.URL.Query().Get("page") // 获取 page 的值
    fmt.Fprintf(w, "搜索: %s, 页码: %s", q, page)
}
//结果为"搜索: golang, 页码: 2"
```
在键不存在时，`Get`返回 `""`而非报错，如果键重复出现（如 `?tag=go&tag=web`），`Get` 只返回第一个值；要取全部值，直接访问 `r.URL.Query()["tag"]` 拿到切片。

查询参数**不参与路由匹配**，无论 `?q=xxx` 部分是什么，请求仍然落到同一个路径的处理器
## 路径参数：`r.PathValue()`
路径参数是 URL 路径中可变的那一段，例如 `/r/go123` 里的 `go123`
在短链接服务中，`/r/{short_code}` 就是典型的路径参数使用场景——短码本身就是资源标识的一部分，放在路径里比放在查询参数里更符合 REST 的语义

从 Go 1.22 开始，标准库 `net/http.ServeMux` 原生支持在路由模式中用 `{name}` 声明路径参数，并通过 `r.PathValue("name")` 提取：
```go
mux := http.NewServeMux()
mux.HandleFunc("GET /r/{short_code}", redirectHandler)
func redirectHandler(w http.ResponseWriter, r *http.Request) {
    shortCode := r.PathValue("short_code") // 例如访问 /r/go123 时得到 "go123"
    // 根据 shortCode 查找并重定向
}
```
注意两点：**参数名必须与注册模式中的 `{name}` 完全一致**
路径参数的一个关键特点是：**它参与路由匹配**。`/r/go123` 和 `/r/baidu` 会被同一个模式 `GET /r/{short_code}` 匹配，但 `/api/links/go123` 不会被这个模式匹配