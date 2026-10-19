package main

import (
	"errors"
	"strings"
	"time"
)

// validateCreateRequest 校验创建预约的请求。
func validateCreateRequest(req CreateBookingRequest) (Booking, error) {
	project := strings.TrimSpace(req.Project)
	if project == "" {
		return Booking{}, errors.New("项目名不能为空")
	}

	start, err := parseTime(req.Start)
	if err != nil {
		return Booking{}, errors.New("开始时间格式错误，应为 2006-01-02 15:04")
	}
	end, err := parseTime(req.End)
	if err != nil {
		return Booking{}, errors.New("结束时间格式错误，应为 2006-01-02 15:04")
	}

	if !end.After(start) {
		return Booking{}, errors.New("结束时间必须晚于开始时间")
	}
	if end.Sub(start) > 4*time.Hour {
		return Booking{}, errors.New("单次预约不能超过 4 小时")
	}

	return Booking{
		Project: project,
		Start:   req.Start,
		End:     req.End,
		Status:  StatusBooking,
	}, nil
}
