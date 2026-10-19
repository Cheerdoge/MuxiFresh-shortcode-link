### 题目描述
muxi有非常多项目小组，但n507只有一个
当某个项目想要线下开会，到达507却发现里面已经坐满了人
为了避免这种情况发生，wjj学长设计了一个507预约系统，请你帮助他完成部分功能
### 功能要求

#### 健康检查
- 通过`GET`请求检查服务是否正常运行
- 路径为`/health`
- 访问后在页面显示`Hi! Welcome to Muxi507!`
#### 预约
- 通过`POST`请求创建预约
- 预约内容需包含**项目名、预约开始时间、预约结束时间和预约状态**
- 项目名不能为空，开始时间必须晚于服务器当前时间，结束时间必须晚于开始时间
- 每条预约需由服务端分配唯一的**正整数**ID，状态默认为`booking`
- 若预约时间与其他未取消的预约重叠，则预约失败，同一项目也不能重复占用同一时间段
- 两段预约可以首尾相接，例如14点到15点与15点到16点不算冲突
- 已取消的预约不再占用时间
- 创建成功后，返回该预约的ID及各项信息
#### 取消预约
- 通过`POST`请求取消预约，使用预约ID指定要取消的记录
- ID不合法或对应预约不存在时，取消失败
- 只允许取消未开始的预约；到达开始时间后，无论正在使用中还是已经结束，均不能取消
- 取消成功后，将状态修改为`cancelled`
- 未开始且已经取消的预约，重复取消仍视为成功
- 仅需维护`booking`和`cancelled`两个状态，未取消的预约在开始或结束后仍保持`booking`
#### 数据管理
- 使用内存存储即可
- 同一次运行期间，预约ID不得重复，取消预约后也不得重复使用其ID

### 加分项
- **正确处理并发访问**：考虑多个请求同时访问的情况，避免创建冲突预约或产生重复ID
- **数据持久化**：程序重启后能够恢复预约记录，并避免新旧预约ID重复

### 代码框架
>wjj学长帮你写了一部分代码，这些代码是一些工具函数，~~快说谢谢wjj学长~~
>当然，你也可以自行编写

```go
type Response struct {
    Code int         `json:"code"`
    Msg  string      `json:"msg"`
    Data interface{} `json:"data"`
}

func writeJSON(w http.ResponseWriter, httpStatus int, body any) {
    w.Header().Set("Content-Type", "application/json; charset=utf-8")
    w.WriteHeader(httpStatus)
    //TODO
}  

func OK(w http.ResponseWriter, data any) {
    writeJSON(w, http.StatusOK, Response{
        Code: 200,
        Msg:  "success",
        Data: data,
    })
}

func Fail(w http.ResponseWriter, httpStatus, code int, msg string) {
    writeJSON(w, httpStatus, Response{
        Code: code,
        Msg:  msg,
        Data: nil,
    })
}

  
func DecodeRequest() {
    //TODO
}
```

### Tips
1. JSON的用法可参考 [让数据在网络上流转](https://vcnay0rphntt.feishu.cn/wiki/KuIjw6QndilG0MkcWrAcSZY1nQz)
2. time包的用法:
3. 如需要进行测试，可使用[Apifox网页版](https://app.apifox.com/user/login)
4. 尽量写，能写多少是多少，将根据完成度给分。
