package main

const (
	StatusBooking   = "booking"
	StatusInUse     = "in_use"
	StatusDone      = "done"
	StatusCancelled = "cancelled"
)

// Booking 是一条预约记录。
// 字段后面的 `json:"..."` 是结构体标签，用来指定它在 JSON 里的名字。
type Booking struct {
	ID      int    `json:"id"`
	Project string `json:"project"`
	Start   string `json:"start"`
	End     string `json:"end"`
	Status  string `json:"status"`
}

// CreateBookingRequest 是创建预约时的请求体。
// 注意：这里没有 status 字段，新预约的状态由服务端统一设为 booking。
type CreateBookingRequest struct {
	Project string `json:"project"`
	Start   string `json:"start"`
	End     string `json:"end"`
}

// ListBookingsData 是 GET /api/bookings 成功时的 data。
type ListBookingsData struct {
	Total    int       `json:"total"`
	Bookings []Booking `json:"bookings"`
}
