package main

import (
	"errors"
	"time"
)

// timeLayout 是本题统一的时间格式。
// 注意：Go 的时间格式化用的是“参考时间” 2006-01-02 15:04:05，
// 所以这里的 2006、01、02、15、04 不能随便改。
const timeLayout = "2006-01-02 15:04"

// parseTime 把字符串解析成 time.Time，使用本机时区。
// 解析后再格式化回字符串对比一次，保证输入严格符合 timeLayout，
// 例如 "2026-10-20 9:00" 这种缺前导零的写法也会被拒绝。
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

// formatTime 把 time.Time 格式化回本题要求的字符串。
func formatTime(t time.Time) string {
	return t.Format(timeLayout)
}
