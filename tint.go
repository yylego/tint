package tint

import (
	"fmt"
	"strings"
)

const (
	BLACK   = COLOR("\033[1;30m%s\033[0m") // Bold Black // 粗体黑色
	RED     = COLOR("\033[1;31m%s\033[0m") // Bold Red // 粗体红色
	GREEN   = COLOR("\033[1;32m%s\033[0m") // Bold Green // 粗体绿色
	YELLOW  = COLOR("\033[1;33m%s\033[0m") // Bold Yellow // 粗体黄色
	BLUE    = COLOR("\033[1;34m%s\033[0m") // Bold Blue // 粗体蓝色
	MAGENTA = COLOR("\033[1;35m%s\033[0m") // Bold Magenta // 粗体洋红
	CYAN    = COLOR("\033[1;36m%s\033[0m") // Bold Cyan // 粗体青色
	WHITE   = COLOR("\033[1;37m%s\033[0m") // Bold White // 粗体白色

	GRAY    = COLOR("\033[1;90m%s\033[0m") // Bold Bright Black // 粗体亮黑色 (灰色)
	SCARLET = COLOR("\033[1;91m%s\033[0m") // Bold Bright Red // 粗体鲜红色
	LIME    = COLOR("\033[1;92m%s\033[0m") // Bold Bright Green // 粗体柠檬绿色
	AMBER   = COLOR("\033[1;93m%s\033[0m") // Bold Bright Yellow // 粗体琥珀色
	AZURE   = COLOR("\033[1;94m%s\033[0m") // Bold Bright Blue // 粗体天蓝色
	PINK    = COLOR("\033[1;95m%s\033[0m") // Bold Bright Magenta // 粗体粉红色
	AQUA    = COLOR("\033[1;96m%s\033[0m") // Bold Bright Cyan // 粗体水青色
	IVORY   = COLOR("\033[1;97m%s\033[0m") // Bold Bright White // 粗体雪白

	ORANGE    = COLOR("\033[1;38;5;202m%s\033[0m") // Bold Orange // 粗体橙色
	VIOLET    = COLOR("\033[1;38;5;93m%s\033[0m")  // Bold Violet // 粗体紫罗兰色
	TEAL      = COLOR("\033[1;38;5;30m%s\033[0m")  // Bold Teal // 粗体青绿色
	INDIGO    = COLOR("\033[1;38;5;54m%s\033[0m")  // Bold Indigo // 粗体靛蓝色
	CORAL     = COLOR("\033[1;38;5;203m%s\033[0m") // Bold Coral // 粗体珊瑚色
	BRONZE    = COLOR("\033[1;38;5;130m%s\033[0m") // Bold Bronze // 粗体青铜色
	CRIMSON   = COLOR("\033[1;38;5;124m%s\033[0m") // Bold Crimson // 粗体深红色
	TURQUOISE = COLOR("\033[1;38;5;45m%s\033[0m")  // Bold Turquoise // 粗体绿松石色

	GOLD   = COLOR("\033[1;38;5;220m%s\033[0m") // Bold Gold // 粗体金色
	SILVER = COLOR("\033[1;38;5;7m%s\033[0m")   // Bold Silver // 粗体银色
	NAVY   = COLOR("\033[1;38;5;17m%s\033[0m")  // Bold Navy // 粗体海军蓝
)

type COLOR string

func NewCOLOR(format string) COLOR {
	return COLOR(format)
}

// Sprintf formats arguments according to format string and applies tint
// Sprintf 根据格式字符串格式化参数并应用颜色
func (co COLOR) Sprintf(format string, args ...interface{}) string {
	return co.Sprint(fmt.Sprintf(format, args...))
}

// Sprint joins arguments with space and applies tint to each line
// Sprint 用空格连接参数并对每行应用颜色
func (co COLOR) Sprint(args ...interface{}) string {
	var messages = make([]string, 0, len(args))
	for _, v := range args {
		messages = append(messages, fmt.Sprint(v))
	}
	msg := strings.Join(messages, " ")
	sps := strings.Split(msg, "\n")

	newLines := make([]string, 0, len(sps))
	for _, sub := range sps {
		newLines = append(newLines, fmt.Sprintf(string(co), sub))
	}
	res := strings.Join(newLines, "\n")
	return res
}

func (co COLOR) ShowMessage(msgs ...any) {
	fmt.Println(co.Sprint("----------------------------------------"))
	fmt.Println(co.Sprint("----------------------------------------"))
	fmt.Println(co.Sprint(msgs...))
	fmt.Println(co.Sprint("----------------------------------------"))
	fmt.Println(co.Sprint("----------------------------------------"))
}
