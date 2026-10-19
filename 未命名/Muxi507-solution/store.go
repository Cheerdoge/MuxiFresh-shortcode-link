package main

import (
	"sort"
	"sync"
)

var (
	bookings   = make(map[int]Booking)
	nextID     = 1
	bookingsMu sync.RWMutex
)

func getBooking(id int) (Booking, bool) {
	bookingsMu.RLock()
	defer bookingsMu.RUnlock()
	b, ok := bookings[id]
	return b, ok
}

func updateBooking(b Booking) {
	bookingsMu.Lock()
	defer bookingsMu.Unlock()
	bookings[b.ID] = b
}

// addBooking 保存一条新预约，并返回带 id 的完整记录。
func addBooking(b Booking) Booking {
	bookingsMu.Lock()
	defer bookingsMu.Unlock()
	b.ID = nextID
	nextID++
	bookings[b.ID] = b
	return b
}

// listBookings 返回全部预约，按 start 升序、id 升序排列。
// 没有数据时返回空切片，保证 JSON 里是 [] 而不是 null。
func listBookings() []Booking {
	bookingsMu.RLock()
	defer bookingsMu.RUnlock()

	out := make([]Booking, 0, len(bookings))
	for _, b := range bookings {
		out = append(out, b)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Start == out[j].Start {
			return out[i].ID < out[j].ID
		}
		return out[i].Start < out[j].Start
	})
	return out
}
