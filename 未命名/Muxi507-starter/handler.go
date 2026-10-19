package main

import "net/http"

// handleCreateBooking 处理 POST /api/bookings。
//
// 实现步骤（细节见 docs/02、docs/03）：
//  1. 用 isJSON 检查 Content-Type，不是 JSON 返回 415
//  2. 用 readJSON 把请求体解码到 CreateBookingRequest，失败返回 400
//  3. 用 validateCreateRequest 校验，失败返回 400
//  4. 用 findConflict 检查时段冲突，冲突返回 409
//  5. 用 addBooking 保存，返回 200 和完整预约
func handleCreateBooking(w http.ResponseWriter, r *http.Request) {
	Fail(w, http.StatusInternalServerError, "handleCreateBooking 尚未实现")
}

// handleListBookings 处理 GET /api/bookings。
//
// 实现步骤：
//  1. 调用 listBookings 拿到全部预约
//  2. 返回 200，data 里放 total 和 bookings
func handleListBookings(w http.ResponseWriter, r *http.Request) {
	Fail(w, http.StatusInternalServerError, "handleListBookings 尚未实现")
}

// handleCheckin 处理 POST /api/bookings/{id}/checkin。
//
// 实现步骤：
//  1. 用 idFromPath 取 id，失败返回 400
//  2. 用 getBooking 查记录，不存在返回 404
//  3. 只有 booking 状态可以签到，否则返回 409
//  4. 校验当前时间是否落在 [start-15min, end) 内，太早或太晚返回 400
//  5. 把状态改成 in_use，保存并返回 200
func handleCheckin(w http.ResponseWriter, r *http.Request) {
	Fail(w, http.StatusInternalServerError, "handleCheckin 尚未实现")
}

// handleFinish 处理 POST /api/bookings/{id}/finish。
//
// 实现步骤：
//  1. 用 idFromPath 取 id，失败返回 400
//  2. 用 getBooking 查记录，不存在返回 404
//  3. 只有 in_use 状态可以结束，否则返回 409
//  4. 把状态改成 done，保存并返回 200
func handleFinish(w http.ResponseWriter, r *http.Request) {
	Fail(w, http.StatusInternalServerError, "handleFinish 尚未实现")
}

// handleCancel 处理 POST /api/bookings/{id}/cancel。
//
// 实现步骤：
//  1. 用 idFromPath 取 id，失败返回 400
//  2. 用 getBooking 查记录，不存在返回 404
//  3. 只有 booking 状态可以取消，否则返回 409（in_use 也不能取消）
//  4. 把状态改成 cancelled，保存并返回 200
func handleCancel(w http.ResponseWriter, r *http.Request) {
	Fail(w, http.StatusInternalServerError, "handleCancel 尚未实现")
}
