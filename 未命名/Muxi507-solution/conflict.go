package main

import "time"

// findConflict 判断 [start, end) 是否与已有有效预约重叠。
// 只有 booking / in_use 参与判断；done / cancelled 不占用时段。
func findConflict(start, end time.Time) (Booking, bool) {
	for _, b := range listBookings() {
		if b.Status != StatusBooking && b.Status != StatusInUse {
			continue
		}
		oldStart, err := parseTime(b.Start)
		if err != nil {
			continue
		}
		oldEnd, err := parseTime(b.End)
		if err != nil {
			continue
		}
		// 半开区间重叠公式：newStart < oldEnd && oldStart < newEnd
		if start.Before(oldEnd) && oldStart.Before(end) {
			return b, true
		}
	}
	return Booking{}, false
}
