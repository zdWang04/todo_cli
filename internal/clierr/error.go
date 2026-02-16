package clierr

import "fmt"

// cli错误
type clierror struct {
	err        error  // 由库调用产生的错误
	msg        string // 人类可读错误
	subCommand string // 字命令名
	flag       string // flag 名
}

func (e *clierror) Error() string {
	// clierror 错误格式化输出
	return fmt.Sprintf("\n❌ [CLI Error]\n  SubCommand: %s\n  Flag:       %s\n  Message:    %s\n  Internal:   %v",
		e.subCommand, e.flag, e.msg, e.err)
}

func (e *clierror) Unwrap() error {

	return e.err
}

func New(sub, flag, msg string, err error) *clierror {
	return &clierror{
		subCommand: sub,
		flag:       flag,
		msg:        msg,
		err:        err,
	}
}
