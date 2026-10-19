# Muxi 507 预约系统 · 骨架代码

这是发给考生的起始项目。路由、数据结构、响应封装、时间解析等基础设施已经写好，你只需要补全标有 `TODO(考生)` 的部分。

## 先跑起来

```bash
cd Muxi507-starter
go run .
```

另开一个终端：

```bash
curl http://localhost:8080/health
# ok
```

如果看到 `Muxi 507 booking server listening on :8080`，说明骨架没问题。

> 现在访问业务接口会返回 500，因为 JSON 工具函数和 handler 还是空的。这是正常的，按下面的 TODO 顺序补即可。

## TODO 清单

建议按顺序完成，每完成一项就用 curl 或 PowerShell 测一下。

- [ ] `response.go` → `writeJSON`：设置 Content-Type、写状态码、用 `json.NewEncoder` 编码
- [ ] `request.go` → `readJSON`：用 `json.NewDecoder` 解码请求体
- [ ] `validate.go` → `validateCreateRequest`：项目名、时间格式、结束时间、4 小时上限
- [ ] `store.go` → `addBooking`：分配自增 id 并保存
- [ ] `store.go` → `listBookings`：map 转切片、按开始时间排序、空列表返回 `[]`
- [ ] `conflict.go` → `findConflict`：半开区间冲突判断
- [ ] `handler.go` → `handleCreateBooking`：415 → 400 → 409 → 200
- [ ] `handler.go` → `handleListBookings`：返回 total 和 bookings
- [ ] `handler.go` → `handleCheckin`：状态、签到窗口、改成 in_use
- [ ] `handler.go` → `handleFinish`：in_use → done
- [ ] `handler.go` → `handleCancel`：booking → cancelled，in_use 拒绝

加分项（不影响必做）：

- [ ] `GET /api/bookings/{id}` 详情接口
- [ ] 数据持久化到 JSON 文件
- [ ] 优雅关闭
- [ ] `sync.RWMutex`
- [ ] 请求日志
- [ ] 端口配置
- [ ] 第三方库

## 文件地图

| 文件 | 作用 |
| --- | --- |
| `main.go` | 注册路由、启动 HTTP 服务、`/health` 自检 |
| `model.go` | `Booking`、请求体、列表响应、状态常量 |
| `response.go` | 统一响应信封 `Response`、`OK` / `Fail`、待补的 `writeJSON` |
| `request.go` | Content-Type 判断、待补的 `readJSON` |
| `timeutil.go` | 时间格式常量、`parseTime`、`formatTime` |
| `util.go` | `idFromPath`，把路径里的 `{id}` 转成整数 |
| `store.go` | 内存存储、查询/更新、待补的 `addBooking` / `listBookings` |
| `conflict.go` | 待补的 `findConflict` |
| `validate.go` | 待补的 `validateCreateRequest` |
| `handler.go` | 5 个 handler，待补全 |

## 接口速查

| 功能 | 方法 | 路径 |
| --- | --- | --- |
| 创建预约 | POST | `/api/bookings` |
| 全部预约 | GET | `/api/bookings` |
| 签到 | POST | `/api/bookings/{id}/checkin` |
| 结束 | POST | `/api/bookings/{id}/finish` |
| 取消 | POST | `/api/bookings/{id}/cancel` |
| 自检 | GET | `/health` |

## 请求示例

PowerShell：

```powershell
$body = @{
    project = "muxi-backend"
    start   = "2026-10-20 14:00"
    end     = "2026-10-20 16:00"
} | ConvertTo-Json

Invoke-RestMethod -Method Post -Uri "http://localhost:8080/api/bookings" `
    -ContentType "application/json" -Body $body
```

curl：

```bash
curl -i -X POST http://localhost:8080/api/bookings \
  -H "Content-Type: application/json" \
  -d '{"project":"muxi-backend","start":"2026-10-20 14:00","end":"2026-10-20 16:00"}'
```

## 讲解文档

- [00-考前必读](00-考前必读.md)
- [01-JSON 与请求体](01-JSON与请求体.md)
- [02-HTTP 与路由](02-HTTP与路由.md)
- [03-时间与冲突](03-时间与冲突.md)
- [04-状态机与存储](04-状态机与存储.md)
- [05-自测与调试](05-自测与调试.md)
- [06-加分项](06-加分项.md)
