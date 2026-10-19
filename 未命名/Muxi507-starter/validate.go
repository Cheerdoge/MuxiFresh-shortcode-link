package main

import "errors"

// validateCreateRequest 校验创建预约的请求。
// 校验通过时返回一条尚未分配 id 的 Booking（status 为 booking）。
//
// TODO(考生): 按 docs/03 的说明补全这个函数：
//   - 去掉 project 首尾空格，空字符串返回错误
//   - 用 parseTime 解析 start 和 end，解析失败返回错误
//   - end 必须晚于 start
//   - end.Sub(start) 不能超过 4 小时
//
// 返回的 error 会被 handler 放进 400 响应的 msg 里。
func validateCreateRequest(req CreateBookingRequest) (Booking, error) {
	// TODO
	return Booking{}, errors.New("validateCreateRequest 尚未实现：请阅读 docs/03-时间与冲突.md")
}
