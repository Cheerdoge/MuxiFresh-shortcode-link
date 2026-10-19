package main

import "time"

// findConflict 判断 [start, end) 是否与已有预约重叠。
//
// TODO(考生): 按 docs/03 的说明补全这个函数：
//   - 遍历 listBookings() 返回的所有预约
//   - 只考虑状态为 booking 或 in_use 的预约
//   - 把每条记录的 Start、End 解析成 time.Time
//   - 用半开区间判断是否重叠：start < 已有.end && 已有.start < end
//   - 找到第一条冲突就返回它和 true；没有冲突返回 Booking{} 和 false
func findConflict(start, end time.Time) (Booking, bool) {
	// TODO
	return Booking{}, false
}
