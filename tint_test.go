package tint_test

import (
	"testing"

	"github.com/pkg/errors"
	"github.com/stretchr/testify/require"
	"github.com/yylego/tint"
)

// TestExample tests basic error handling
// TestExample 测试基本错误处理
func TestExample(t *testing.T) {
	require.Error(t, errors.New("wrong"))
}

// colors defines the complete palette of available tint constants
// colors 定义所有可用的颜色常量调色板
var colors = []tint.COLOR{
	tint.BLACK,
	tint.RED,
	tint.GREEN,
	tint.YELLOW,
	tint.BLUE,
	tint.MAGENTA,
	tint.CYAN,
	tint.WHITE,
	tint.GRAY,
	tint.SCARLET,
	tint.LIME,
	tint.AMBER,
	tint.AZURE,
	tint.PINK,
	tint.AQUA,
	tint.IVORY,
	tint.ORANGE,
	tint.VIOLET,
	tint.TEAL,
	tint.INDIGO,
	tint.CORAL,
	tint.BRONZE,
	tint.CRIMSON,
	tint.TURQUOISE,
	tint.GOLD,
	tint.SILVER,
	tint.NAVY,
}

// TestCOLOR_Sprint tests Sprint method with multi-line text
// TestCOLOR_Sprint 测试 Sprint 方法处理多行文本
func TestCOLOR_Sprint(t *testing.T) {
	args := []any{"a", "b", "c", "\n", "x", "y", "z", "\n", 1, 2, 3}
	for _, co := range colors {
		t.Log(co.Sprint(args...))
	}
}

// TestCOLOR_ShowMessage tests ShowMessage with decorative borders
// TestCOLOR_ShowMessage 测试 ShowMessage 显示带装饰边框的消息
func TestCOLOR_ShowMessage(t *testing.T) {
	args := []any{"a", "b", "c", "\n", "x", "y", "z", "\n", 1, 2, 3}
	for _, co := range colors {
		co.ShowMessage(args...)
	}
}

// TestCOLOR_Sprintf tests Sprintf method with format string
// TestCOLOR_Sprintf 测试 Sprintf 方法的格式化字符串功能
func TestCOLOR_Sprintf(t *testing.T) {
	for _, co := range colors {
		t.Log(co.Sprintf("name: %s, age: %d", "test", 18))
	}
}

// TestNewCOLOR tests custom tint creation with ANSI codes
// TestNewCOLOR 测试使用 ANSI 代码创建自定义颜色
func TestNewCOLOR(t *testing.T) {
	t.Run("case-1", func(t *testing.T) {
		co := tint.NewCOLOR("\033[102m%s\033[0m")
		t.Log(co.Sprint("a b c"))
	})
	t.Run("case-2", func(t *testing.T) {
		co := tint.NewCOLOR("\033[42m%s\033[0m")
		t.Log(co.Sprint("a b c"))
	})
	t.Run("case-3", func(t *testing.T) {
		co := tint.NewCOLOR("\033[32m%s\033[0m")
		t.Log(co.Sprint("a b c"))
	})
}
