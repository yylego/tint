[![GitHub Workflow Status (branch)](https://img.shields.io/github/actions/workflow/status/yylego/tint/release.yml?branch=main&label=BUILD)](https://github.com/yylego/tint/actions/workflows/release.yml?query=branch%3Amain)
[![GoDoc](https://pkg.go.dev/badge/github.com/yylego/tint)](https://pkg.go.dev/github.com/yylego/tint)
[![Coverage Status](https://img.shields.io/coveralls/github/yylego/tint/main.svg)](https://coveralls.io/github/yylego/tint?branch=main)
[![Supported Go Versions](https://img.shields.io/badge/Go-1.22--1.25-lightgrey.svg)](https://go.dev/)
[![GitHub Release](https://img.shields.io/github/release/yylego/tint.svg)](https://github.com/yylego/tint/releases)
[![Go Report Card](https://goreportcard.com/badge/github.com/yylego/tint)](https://goreportcard.com/report/github.com/yylego/tint)

# tint

**tint** 是一个简单的 Go 包，为控制台输出添加生动的色彩，具有丰富的调色板和简洁的 API。

---

<!-- TEMPLATE (ZH) BEGIN: LANGUAGE NAVIGATION -->

## 英文文档

[ENGLISH README](README.md)

<!-- TEMPLATE (ZH) END: LANGUAGE NAVIGATION -->

## 核心特性

🌈 **丰富调色板**: 优雅颜色，包含基础色、亮色和独特色调
⚡ **简洁API**: Sprint 方法处理字符串着色，ShowMessage 方法显示突出消息
🔧 **自定义颜色**: NewCOLOR 函数创建自定义色调配置
📝 **多行支持**: 自动处理多行文本，保持颜色一致性
🎨 **丰富色彩**: 从基础的 RED、GREEN、BLUE 到独特的 CORAL、TEAL、VIOLET、GOLD、SILVER、NAVY

## 安装

```bash
go get github.com/yylego/tint
```

## 使用方法

### 基础用法

```go
package main

import (
	"fmt"

	"github.com/yylego/tint"
)

func main() {
	// 基础颜色
	fmt.Println(tint.RED.Sprint("打印红色文本"))
	fmt.Println(tint.GREEN.Sprint("打印绿色文本"))
	fmt.Println(tint.BLUE.Sprint("打印蓝色文本"))

	// 新增的精彩颜色
	fmt.Println(tint.ORANGE.Sprint("打印橙色文本"))
	fmt.Println(tint.VIOLET.Sprint("打印紫罗兰色文本"))
	fmt.Println(tint.TEAL.Sprint("打印青绿色文本"))
	fmt.Println(tint.INDIGO.Sprint("打印靛蓝色文本"))
	fmt.Println(tint.CORAL.Sprint("打印珊瑚色文本"))
}
```

### 显示突出消息

```go
package main

import (
	"github.com/yylego/tint"
)

func main() {
	// 显示带边框的重要消息
	tint.CYAN.ShowMessage("重要通知消息")
	tint.YELLOW.ShowMessage("警告消息")
	tint.RED.ShowMessage("错误消息")
}
```

### 自定义颜色

```go
package main

import (
	"fmt"
	"github.com/yylego/tint"
)

func main() {
	// 使用 ANSI 代码创建自定义颜色
	customColor := tint.NewCOLOR("\033[102m%s\033[0m") // 绿色背景
	fmt.Println(customColor.Sprint("自定义颜色文本"))
}
```

## API 参考

### COLOR 类型方法

- `Sprint(args ...interface{}) string` - 为参数添加色调格式
- `Sprintf(format string, args ...interface{}) string` - 使用格式字符串格式化并添加色调
- `ShowMessage(msgs ...any)` - 显示带装饰边框的消息

## 示例

查看[测试文件](erotic_test.go)了解更多用法示例和色调演示。

<!-- TEMPLATE (ZH) BEGIN: STANDARD PROJECT FOOTER -->
<!-- VERSION 2025-11-25 03:52:28.131064 +0000 UTC -->

## 📄 许可证类型

MIT 许可证 - 详见 [LICENSE](LICENSE)。

---

## 💬 联系与反馈

非常欢迎贡献代码！报告 BUG、建议功能、贡献代码：

- 🐛 **问题报告？** 在 GitHub 上提交问题并附上重现步骤
- 💡 **新颖思路？** 创建 issue 讨论
- 📖 **文档疑惑？** 报告问题，帮助我们完善文档
- 🚀 **需要功能？** 分享使用场景，帮助理解需求
- ⚡ **性能瓶颈？** 报告慢操作，协助解决性能问题
- 🔧 **配置困扰？** 询问复杂设置的相关问题
- 📢 **关注进展？** 关注仓库以获取新版本和功能
- 🌟 **成功案例？** 分享这个包如何改善工作流程
- 💬 **反馈意见？** 欢迎提出建议和意见

---

## 🔧 代码贡献

新代码贡献，请遵循此流程：

1. **Fork**：在 GitHub 上 Fork 仓库（使用网页界面）
2. **克隆**：克隆 Fork 的项目（`git clone https://github.com/yourname/repo-name.git`）
3. **导航**：进入克隆的项目（`cd repo-name`）
4. **分支**：创建功能分支（`git checkout -b feature/xxx`）
5. **编码**：实现您的更改并编写全面的测试
6. **测试**：（Golang 项目）确保测试通过（`go test ./...`）并遵循 Go 代码风格约定
7. **文档**：面向用户的更改需要更新文档
8. **暂存**：暂存更改（`git add .`）
9. **提交**：提交更改（`git commit -m "Add feature xxx"`）确保向后兼容的代码
10. **推送**：推送到分支（`git push origin feature/xxx`）
11. **PR**：在 GitHub 上打开 Merge Request（在 GitHub 网页上）并提供详细描述

请确保测试通过并包含相关的文档更新。

---

## 🌟 项目支持

非常欢迎通过提交 Merge Request 和报告问题来贡献此项目。

**项目支持：**

- ⭐ **给予星标**如果项目对您有帮助
- 🤝 **分享项目**给团队成员和（golang）编程朋友
- 📝 **撰写博客**关于开发工具和工作流程 - 我们提供写作支持
- 🌟 **加入生态** - 致力于支持开源和（golang）开发场景

**祝你用这个包编程愉快！** 🎉🎉🎉

<!-- TEMPLATE (ZH) END: STANDARD PROJECT FOOTER -->

---

## GitHub 标星点赞

[![Stargazers](https://starchart.cc/yylego/tint.svg?variant=adaptive)](https://starchart.cc/yylego/tint)
