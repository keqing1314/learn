package main

import (
	"errors"
	"fmt"
)

// error是错误类型的一种，这个类型其实是一个接口
// 创建error 通常使用errors.New或者fmt.Errof
var myErr = errors.New("自定义error")
var _ = fmt.Errorf("自定义error1%w", myErr)

// go语言中内置的error很简单，但是有时候表达不足
// 所以我们也可以自定义error,毕竟error是一个接口，
// 只要实现了接口就是error类型

type myError struct {
	code int
	msg  string
}

// 实现error接口
func (m myError) Error() string {
	return fmt.Sprintf("code:%d,msg=%s", m.code, m.msg)
}

func NewMyError(code int, msg string) error {
	return myError{
		code: code,
		msg:  msg,
	}
}

func Code(err error) int {
	if e, ok := err.(myError); ok {
		return e.code
	}

	return -1
}

func Msg(err error) string {
	if e, ok := err.(myError); ok {
		return e.msg
	}
	return ""
}

func main() {
	err := NewMyError(404, "not found")
	fmt.Printf("code=%d, msg=%s\n", Code(err), Msg(err))
	// code=404, msg=not found
}
