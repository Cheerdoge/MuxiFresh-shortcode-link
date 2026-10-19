# Muxi 507 预约系统 · 评分细则（教师用）

> 配合 [Muxi507-booking.md](Muxi507-booking-ai.md)、[Muxi507-starter](未命名/Muxi507-starter/README.md)、[Muxi507-solution](未命名/Muxi507-solution/README.md) 使用。  
> 参考题解只给命题人和助教，不随考生材料分发。

## 一、总分构成

| 部分 | 分值 |
| --- | --- |
| 必做：启动与响应框架 | 10 |
| 必做：JSON 工具函数 | 10 |
| 必做：创建预约 | 20 |
| 必做：冲突检测 | 15 |
| 必做：预约列表 | 10 |
| 必做：取消预约 | 10 |
| 必做：签到 / 结束状态机 | 10 |
| 必做小计 | **85** |
| 加分：查看详情 | 5 |
| 加分：持久化 | 3 |
| 加分：优雅关闭 | 2 |
| 加分：RWMutex | 2 |
| 加分：日志 / 端口 / 第三方库 | 3 |
| 加分小计 | **15** |
| **合计** | **100** |

## 二、判分点

### 1. 启动与响应框架（10 分）

| 判分点 | 分值 | 说明 |
| --- | --- | --- |
| `go build ./...` 通过 | 3 | 编译不过，后续只能按代码给少量分 |
| `go run .` 能启动并监听 8080 | 3 | 启动报错不给 |
| `GET /health` 返回 `ok` | 2 | 用于确认服务活着 |
| 业务响应带 `Content-Type: application/json; charset=utf-8` | 2 | 抽查创建或列表响应头 |

### 2. JSON 工具函数（10 分）

| 判分点 | 分值 | 说明 |
| --- | --- | --- |
| 能把合法请求体解码到结构体 | 5 | 创建接口能拿到 `project/start/end` |
| 能编码响应并正确写状态码 | 5 | 返回体是合法 JSON，`code` 与 HTTP 状态一致 |

> 这一项与创建接口有重叠。若创建正常但 JSON 工具明显是手写字符串拼接，仍给分；若创建完全不可用，按代码判断两个函数是否正确。

### 3. 创建预约（20 分）

| 判分点 | 分值 | 说明 |
| --- | --- | --- |
| 正常创建返回 200 | 4 | 状态码、`code` |
| `id` 从 1 开始自增 | 3 | 连续创建两条，第二条 `id=2` |
| `status` 为 `booking` | 3 | 客户端传 `status` 也应被忽略 |
| 字段完整回显 | 2 | `id/project/start/end/status` |
| 空项目名返回 400 | 1 | 含纯空格 |
| 时间格式错误返回 400 | 1 | 带秒、斜杠、缺前导零 |
| `end <= start` 返回 400 | 1 | 相等、倒置都算 |
| 超过 4 小时返回 400 | 1 | 恰好 4 小时应允许 |
| 坏 JSON / 空 body 返回 400 | 2 | 不是合法 JSON |
| 错误 Content-Type 返回 415 | 2 | `text/plain` |

### 4. 冲突检测（15 分）

| 判分点 | 分值 | 说明 |
| --- | --- | --- |
| 重叠返回 409 | 5 | HTTP 409，`msg` 语义正确即可 |
| 普通交叉（14–16 vs 15–17） | 2 | 必须拦住 |
| 相邻（14–16 vs 16–17） | 2 | 必须放行 |
| 包含 / 被包含 | 2 | 必须拦住 |
| 取消后同一时段可重约 | 2 | `cancelled` 不占时段 |
| 结束后同一时段可重约 | 2 | `done` 不占时段 |

### 5. 预约列表（10 分）

| 判分点 | 分值 | 说明 |
| --- | --- | --- |
| 返回全部预约 | 4 | 包括 `cancelled`、`done` |
| 按 `start` 升序，`start` 相同按 `id` 升序 | 3 | 乱序不给 |
| 空列表返回 `[]` 和 `total: 0` | 3 | 返回 `null` 不给这 3 分 |

### 6. 取消预约（10 分）

| 判分点 | 分值 | 说明 |
| --- | --- | --- |
| `booking → cancelled` | 5 | 返回更新后的记录 |
| `in_use` 取消返回 409 | 3 | 对应“使用中不可取消” |
| 不存在返回 404；id 非正整数返回 400 | 2 | 各 1 分 |

### 7. 签到 / 结束状态机（10 分）

| 判分点 | 分值 | 说明 |
| --- | --- | --- |
| 窗口内签到成功，`booking → in_use` | 4 | 返回更新后的记录 |
| 签到窗口校验：太早 / 太晚返回 400 | 3 | 窗口 `[start-15min, end)` |
| `in_use → done` 结束成功 | 3 | 非 `in_use` 返回 409 |

### 8. 加分项（15 分）

| 判分点 | 分值 | 说明 |
| --- | --- | --- |
| `GET /api/bookings/{id}` 详情 | 5 | 200 / 404，3 + 2 |
| 数据持久化 | 3 | 重启后数据还在 |
| 优雅关闭 | 2 | Ctrl+C 正常退出，无报错 |
| RWMutex | 2 | 代码中有读写锁且使用正确 |
| 请求 / 错误日志 | 1 | 终端有日志 |
| 端口配置 | 1 | 参数或环境变量可改端口 |
| 第三方库 | 1 | 使用且接口行为一致 |

## 三、手工测试准备

### 环境

- 已安装 Go 1.22+。
- PowerShell 5.1 或 7 均可；下面的辅助函数用 `try/catch` 兼容两者。
- 进入考生提交目录，先 `go build ./...`。

### 辅助函数

```powershell
function Req {
    param(
        [string]$Method,
        [string]$Path,
        [string]$Body,
        [string]$ContentType = "application/json"
    )
    $p = @{
        Method          = $Method
        Uri             = "http://localhost:8080$Path"
        UseBasicParsing = $true
    }
    if ($Body) {
        $p.ContentType = $ContentType
        $p.Body        = $Body
    }
    try {
        $resp = Invoke-WebRequest @p
        [pscustomobject]@{
            Status = [int]$resp.StatusCode
            Body   = $resp.Content
        }
    } catch [System.Net.WebException] {
        $webResp = $_.Exception.Response
        $reader  = New-Object System.IO.StreamReader(
            $webResp.GetResponseStream(),
            [System.Text.Encoding]::UTF8
        )
        [pscustomobject]@{
            Status = [int]$webResp.StatusCode
            Body   = $reader.ReadToEnd()
        }
    }
}
```

启动服务：

```powershell
go run .
```

每次开始新一轮测试前重启服务，清空内存数据。

### 固定时间用例

```powershell
Req POST /api/bookings '{"project":"muxi-backend","start":"2026-10-20 14:00","end":"2026-10-20 16:00"}'
Req POST /api/bookings '{"project":"muxi-frontend","start":"2026-10-20 15:00","end":"2026-10-20 17:00"}'
Req POST /api/bookings '{"project":"muxi-frontend","start":"2026-10-20 16:00","end":"2026-10-20 17:00"}'
```

预期：200 / 409 / 200。

### 动态时间用例（签到）

```powershell
$start = (Get-Date).AddMinutes(-5).ToString("yyyy-MM-dd HH:mm")
$end   = (Get-Date).AddMinutes(55).ToString("yyyy-MM-dd HH:mm")
$body  = @{ project = "checkin-test"; start = $start; end = $end } | ConvertTo-Json -Compress

$r = Req POST /api/bookings $body
$r.Status
$id = ($r.Body | ConvertFrom-Json).data.id

Req POST "/api/bookings/$id/checkin"
Req POST "/api/bookings/$id/checkin"   # 409
Req POST "/api/bookings/$id/finish"    # 200
Req POST "/api/bookings/$id/finish"    # 409
Req POST "/api/bookings/$id/cancel"    # 409
```

> 签到用例必须用当前时间构造，不能写死日期，否则窗口一定对不上。

## 四、测试矩阵

| 编号 | 操作 | 期望 | 对应判分点（不可累加） |
| --- | --- | --- | --- |
| A1 | `go build ./...` | 退出码 0 | 启动 3 |
| A2 | `go run .` + `GET /health` | 200，body `ok` | 启动 5 |
| A3 | 创建响应头 | `application/json; charset=utf-8` | 启动 2 |
| B1 | 合法创建 | 200，字段完整，`id=1`，`status=booking` | 创建 12 + JSON 5（不重复计） |
| B2 | 第二条不重叠 | 200，`id=2` | 创建 3 |
| B3 | 坏 JSON | 400 | 创建 2 |
| C1 | 14–16 与 15–17 | 409 | 冲突 7 |
| C2 | 14–16 与 16–17 | 200 | 冲突 2 |
| C3 | 13–15 与 14–16 | 409 | 冲突 2 |
| C4 | 空项目名 | 400 | 创建 1 |
| C5 | `2026-10-20 14:00:00` | 400 | 创建 1 |
| C6 | `end == start` | 400 | 创建 1 |
| C7 | 14:00–18:01 | 400 | 创建 1 |
| C8 | 14:00–18:00 | 200 | 创建 1 |
| C9 | `Content-Type: text/plain` | 415 | 创建 2 |
| D1 | 取消 `booking` | 200，`cancelled` | 取消 5 |
| D2 | 取消后重约同一时段 | 200 | 冲突 2 |
| D3 | 取消 `in_use` | 409 | 取消 3 |
| D4 | 取消不存在 / id `abc` | 404 / 400 | 取消 2 |
| D5 | 重复取消 | 409 | 取消 0（不额外扣） |
| E1 | `GET /api/bookings` | 全部记录，包含 `cancelled` | 列表 4 |
| E2 | 列表顺序 | `start` 升序，`id` 升序 | 列表 3 |
| E3 | 重启后列表（未做持久化的提交） | `total:0`，`bookings:[]` | 列表 3 |
| F1 | 动态时间签到 | 200，`in_use` | 状态机 4 |
| F2 | 提前 2 小时签到 | 400 | 状态机 1.5 |
| F3 | 结束后签到 | 400 | 状态机 1.5 |
| F4 | 重复签到 | 409 | 状态机 0（不额外扣） |
| F5 | `in_use` 结束 | 200，`done` | 状态机 3 |
| F6 | `booking` 直接结束 | 409 | 状态机 0（不额外扣） |
| F7 | `done` 后重约同一时段 | 200 | 冲突 2 |
| G1 | 详情 200 / 404 | 各 3 / 2 | 加分 5 |
| G2 | 重启后数据保留 | 是 | 加分 3 |
| G3 | Ctrl+C | 正常退出 | 加分 2 |
| G4 | 代码检查 RWMutex | 使用正确 | 加分 2 |
| G5 | 日志 / 端口 / 第三方库 | 各 1 | 加分 3 |

> 表中部分分值有重叠（如 B1 同时对应创建和 JSON）。实际判分时按“二、判分点”给总分，测试矩阵只用于确认行为，不重复计分。
>
> 做了持久化的提交：E3 改为验证“重启后数据保留”（对应 G2），不再要求空列表；未做持久化的提交按 E3 执行。

## 五、常见错误与扣分

| 错误 | 影响 | 扣分建议 |
| --- | --- | --- |
| 冲突用闭区间（`<=`） | 相邻时段被误判 409 | 冲突项扣 4 分 |
| 冲突只比较 `start` | 包含 / 被包含漏判 | 冲突项扣 4 分 |
| 冲突不跳过 `done` / `cancelled` | 取消后仍约不上 | 冲突项扣 2 分/项 |
| 取消不释放时段 | 取消后重约失败 | 冲突项扣 2 分 |
| 列表返回 `null` | 空列表不符合要求 | 列表扣 3 分 |
| 签到不校验窗口 | 任何时间都能签到 | 状态机扣 3 分 |
| HTTP 状态码永远是 200 | 客户端无法区分错误 | 每个接口扣 1，最多 3 分 |
| 状态字符串大小写不对 | `Booking` / `in-use` 等 | 最多扣 3 分 |
| `id` 从 0 开始 | 不符合题面 | 创建扣 1 分 |
| 只实现 GET 列表，没实现取消 | 功能缺失 | 按取消项扣分 |
| `msg` 与示例不同 | 语义正确即可 | 不扣分 |
| 错误响应 `data` 为 `null` | 题面允许 | 不扣分 |
| 405 / 未知路径返回文本 | 题面允许 | 不扣分 |
| 使用 `DELETE` 取消而非 `POST .../cancel` | 接口契约不符 | 取消项扣 2 分 |

## 六、成绩记录表

| 项目 | 满分 | 得分 | 备注 |
| --- | --- | --- | --- |
| 启动与响应框架 | 10 | | |
| JSON 工具函数 | 10 | | |
| 创建预约 | 20 | | |
| 冲突检测 | 15 | | |
| 预约列表 | 10 | | |
| 取消预约 | 10 | | |
| 签到 / 结束状态机 | 10 | | |
| 必做小计 | 85 | | |
| 详情 | 5 | | |
| 持久化 | 3 | | |
| 优雅关闭 | 2 | | |
| RWMutex | 2 | | |
| 日志 / 端口 / 第三方库 | 3 | | |
| 加分小计 | 15 | | |
| **总分** | **100** | | |

## 七、判分流程建议

1. 先跑 `go build ./...` 和 `go run .`，确认能启动。
2. 用固定时间用例走创建 / 冲突 / 列表 / 取消。
3. 用动态时间用例走签到 / 结束。
4. 重启一次，测空列表和持久化。
5. 最后看代码，确认 JSON 工具、RWMutex、日志、端口、第三方库等加分项。
6. 边测边在成绩记录表里记分，避免最后凭印象。

## 八、难度复核

- 如果多数考生卡在 JSON：说明文档 01 还需要更细，或把 JSON 工具分值提高。
- 如果多数考生卡在时间冲突：说明文档 03 的例子还不够，或把冲突从 15 分降到 10 分。
- 如果多数考生 2 小时内做完：可以恢复 `?date=` 过滤或空档推荐作为加分。
- 如果多数考生 3 小时做不完必做：把 `finish` 降为加分，或去掉 4 小时上限。
