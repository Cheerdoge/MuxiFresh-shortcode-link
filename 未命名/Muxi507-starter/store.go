package main

var (
	bookings = make(map[int]Booking)
	nextID   = 1
)

// getBooking 按 id 查询预约。
func getBooking(id int) (Booking, bool) {
	b, ok := bookings[id]
	return b, ok
}

// updateBooking 覆盖保存一条已存在的预约。
func updateBooking(b Booking) {
	bookings[b.ID] = b
}

// addBooking 保存一条新预约，并返回带 id 的完整记录。
//
// TODO(考生): 补全这个函数：
//   - 把 nextID 赋给 b.ID
//   - nextID 自增
//   - 把 b 存进 bookings
//   - 返回保存后的 b
func addBooking(b Booking) Booking {
	// TODO
	return Booking{}
}

// listBookings 返回全部预约。
//
// TODO(考生): 补全这个函数：
//   - 把 map 里的记录转成 []Booking
//   - 按 start 升序排序，start 相同时按 id 升序
//   - 没有数据时返回空切片 []，不要返回 nil
//
// 提示：可以用 make([]Booking, 0, len(bookings)) 和 sort.Slice。
func listBookings() []Booking {
	// TODO
	return nil
}
