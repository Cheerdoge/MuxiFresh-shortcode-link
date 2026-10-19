# Muxi 507 预约系统 · 参考题解（教师用）

> 这份代码**只给命题人和助教**使用，不要随考生材料分发。

## 实现了什么

必做：

- 创建预约：415 / 400 / 409 / 200，4 小时上限，半开区间冲突
- 全部预约：包含所有状态，按 `start`、`id` 升序，空列表 `[]`
- 签到：`booking → in_use`，签到窗口 `[start-15min, end)`
- 结束：`in_use → done`
- 取消：`booking → cancelled`，`in_use` 拒绝
- 统一响应信封，HTTP 状态码与 `code` 一致

加分（本仓库已实现）：

- `GET /api/bookings/{id}` 详情
- `sync.RWMutex`
- 请求日志
- 优雅关闭
- `-port` 端口参数

未实现、只在 `06-加分项.md` 给示例：

- 数据持久化
- 第三方库

## 运行

```bash
cd Muxi507-solution
go run .
```

指定端口：

```bash
go run . -port 9090
```

## 手工验收命令（PowerShell）

```powershell
# 1. 创建
$body = @{
    project = "muxi-backend"
    start   = "2026-10-20 14:00"
    end     = "2026-10-20 16:00"
} | ConvertTo-Json
Invoke-RestMethod -Method Post -Uri http://localhost:8080/api/bookings `
    -ContentType "application/json" -Body $body

# 2. 冲突（应 409）
$body2 = @{
    project = "muxi-frontend"
    start   = "2026-10-20 15:00"
    end     = "2026-10-20 17:00"
} | ConvertTo-Json
try {
    Invoke-RestMethod -Method Post -Uri http://localhost:8080/api/bookings `
        -ContentType "application/json" -Body $body2
} catch {
    $_.Exception.Response.StatusCode.value__
}

# 3. 列表
Invoke-RestMethod http://localhost:8080/api/bookings
```

签到需要“当前时间”落在窗口内，可以用：

```powershell
$start = (Get-Date).AddMinutes(-5).ToString("yyyy-MM-dd HH:mm")
$end   = (Get-Date).AddMinutes(55).ToString("yyyy-MM-dd HH:mm")
$body = @{ project = "checkin-test"; start = $start; end = $end } | ConvertTo-Json
$created = Invoke-RestMethod -Method Post -Uri http://localhost:8080/api/bookings `
    -ContentType "application/json" -Body $body
Invoke-RestMethod -Method Post -Uri "http://localhost:8080/api/bookings/$($created.data.id)/checkin"
```

## 实现说明

- 冲突公式：`newStart < oldEnd && oldStart < newEnd`，只对 `booking` / `in_use` 生效。
- 签到窗口用 `now.Before(start.Add(-15*time.Minute))` 和 `now.Before(end)` 判断。
- 列表排序用 `sort.Slice`；返回 `make([]Booking, 0, len(bookings))` 保证空列表是 `[]`。
- `getBooking` / `listBookings` 用读锁，`addBooking` / `updateBooking` 用写锁。
- 创建流程是“先查冲突、再插入”，两个并发创建仍有极小概率同时通过检查；本题不考这个点。若要做严格并发正确，应把“检查 + 插入”放在同一个写锁里。

## 与考生骨架的差异

`Muxi507-starter/` 保留了同样的文件结构和函数签名，只把实现换成 TODO。判分时可以拿两份代码做 diff，快速确认考生补了哪些部分。
