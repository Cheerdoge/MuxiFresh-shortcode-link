package main

import (
	"errors"
	"time"
)

// timeLayout 是本题统一的时间格式。
const timeLayout = "2006-01-02 15:04"

// parseTime 解析时间，并做一次“格式化回字符串”的严格校验。
func parseTime(s string) (time.Time, error) {
	t, err := time.ParseInLocation(timeLayout, s, time.Local)
	if err != nil {
		return time.Time{}, err
	}
	if t.Format(timeLayout) != s {
		return time.Time{}, errors.New("时间格式错误")
	}
	return t, nil
}

func formatTime(t time.Time) string {
	return t.Format(timeLayout)
}
