package main

import (
	"log"
	"net/http"
)

func main() {
	mux := http.NewServeMux()

	// 自检用接口，不计分：访问 /health 返回 ok。
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("ok"))
	})

	// 本题需要实现的接口。路由已经注册好，你只需要补全 handler。
	mux.HandleFunc("POST /api/bookings", handleCreateBooking)
	mux.HandleFunc("GET /api/bookings", handleListBookings)
	mux.HandleFunc("POST /api/bookings/{id}/checkin", handleCheckin)
	mux.HandleFunc("POST /api/bookings/{id}/finish", handleFinish)
	mux.HandleFunc("POST /api/bookings/{id}/cancel", handleCancel)

	log.Println("Muxi 507 booking server listening on :8080")
	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Fatal(err)
	}
}
