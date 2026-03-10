[![GitHub Workflow Status (branch)](https://img.shields.io/github/actions/workflow/status/yylego/tint/release.yml?branch=main&label=BUILD)](https://github.com/yylego/tint/actions/workflows/release.yml?query=branch%3Amain)
[![GoDoc](https://pkg.go.dev/badge/github.com/yylego/tint)](https://pkg.go.dev/github.com/yylego/tint)
[![Coverage Status](https://img.shields.io/coveralls/github/yylego/tint/main.svg)](https://coveralls.io/github/yylego/tint?branch=main)
[![Supported Go Versions](https://img.shields.io/badge/Go-1.22--1.25-lightgrey.svg)](https://go.dev/)
[![GitHub Release](https://img.shields.io/github/release/yylego/tint.svg)](https://github.com/yylego/tint/releases)
[![Go Report Card](https://goreportcard.com/badge/github.com/yylego/tint)](https://goreportcard.com/report/github.com/yylego/tint)

# tint

**tint** is a simple Go package to add vibrant colors to console output with an extensive palette and simple API.

---

<!-- TEMPLATE (EN) BEGIN: LANGUAGE NAVIGATION -->

## CHINESE README

[中文说明](README.zh.md)

<!-- TEMPLATE (EN) END: LANGUAGE NAVIGATION -->

## Main Features

🌈 **Extensive Palette**: Elegant colors including basic colors, bright variants, and unique tones
⚡ **Simple API**: Sprint method to handle simple string coloring and ShowMessage to show highlighted output
🔧 **Custom Colors**: NewCOLOR function to create custom tint configurations
📝 **Multi-line Support**: Automatic handling of multi-line text with consistent coloring
🎨 **Rich Palette**: From basic RED, GREEN, BLUE to exotic CORAL, TEAL, VIOLET, GOLD, SILVER, NAVY

## Installation

```bash
go get github.com/yylego/tint
```

## Usage

### Basic Usage

```go
package main

import (
	"fmt"

	"github.com/yylego/tint"
)

func main() {
	// Basic tint
	fmt.Println(tint.RED.Sprint("print RED text"))
	fmt.Println(tint.GREEN.Sprint("print GREEN text"))
	fmt.Println(tint.BLUE.Sprint("print BLUE text"))

	// Extended tint
	fmt.Println(tint.ORANGE.Sprint("print ORANGE text"))
	fmt.Println(tint.VIOLET.Sprint("print VIOLET text"))
	fmt.Println(tint.TEAL.Sprint("print TEAL text"))
	fmt.Println(tint.INDIGO.Sprint("print INDIGO text"))
	fmt.Println(tint.CORAL.Sprint("print CORAL text"))
}
```

### Show Highlighted Messages

```go
package main

import (
	"github.com/yylego/tint"
)

func main() {
	// Show important messages with borders
	tint.CYAN.ShowMessage("Important notification message")
	tint.YELLOW.ShowMessage("Warning message")
	tint.RED.ShowMessage("Problem message")
}
```

### Custom Colors

```go
package main

import (
	"fmt"
	"github.com/yylego/tint"
)

func main() {
	// Create custom tint with ANSI codes
	customColor := tint.NewCOLOR("\033[102m%s\033[0m") // Green background
	fmt.Println(customColor.Sprint("Custom colored text"))
}
```

## API Reference

### COLOR Type Methods

- `Sprint(args ...interface{}) string` - Format arguments with tint
- `Sprintf(format string, args ...interface{}) string` - Format with format string, then add tint
- `ShowMessage(msgs ...any)` - Show message with decorative borders

## Examples

Check out the [TEST-FILE](erotic_test.go) to see more usage examples and tint demonstrations.

<!-- TEMPLATE (EN) BEGIN: STANDARD PROJECT FOOTER -->
<!-- VERSION 2025-11-25 03:52:28.131064 +0000 UTC -->

## 📄 License

MIT License - see [LICENSE](LICENSE).

---

## 💬 Contact & Feedback

Contributions are welcome! Report bugs, suggest features, and contribute code:

- 🐛 **Mistake reports?** Open an issue on GitHub with reproduction steps
- 💡 **Fresh ideas?** Create an issue to discuss
- 📖 **Documentation confusing?** Report it so we can improve
- 🚀 **Need new features?** Share the use cases to help us understand requirements
- ⚡ **Performance issue?** Help us optimize through reporting slow operations
- 🔧 **Configuration problem?** Ask questions about complex setups
- 📢 **Follow project progress?** Watch the repo to get new releases and features
- 🌟 **Success stories?** Share how this package improved the workflow
- 💬 **Feedback?** We welcome suggestions and comments

---

## 🔧 Development

New code contributions, follow this process:

1. **Fork**: Fork the repo on GitHub (using the webpage UI).
2. **Clone**: Clone the forked project (`git clone https://github.com/yourname/repo-name.git`).
3. **Navigate**: Navigate to the cloned project (`cd repo-name`)
4. **Branch**: Create a feature branch (`git checkout -b feature/xxx`).
5. **Code**: Implement the changes with comprehensive tests
6. **Testing**: (Golang project) Ensure tests pass (`go test ./...`) and follow Go code style conventions
7. **Documentation**: Update documentation to support client-facing changes
8. **Stage**: Stage changes (`git add .`)
9. **Commit**: Commit changes (`git commit -m "Add feature xxx"`) ensuring backward compatible code
10. **Push**: Push to the branch (`git push origin feature/xxx`).
11. **PR**: Open a merge request on GitHub (on the GitHub webpage) with detailed description.

Please ensure tests pass and include relevant documentation updates.

---

## 🌟 Support

Welcome to contribute to this project via submitting merge requests and reporting issues.

**Project Support:**

- ⭐ **Give GitHub stars** if this project helps you
- 🤝 **Share with teammates** and (golang) programming friends
- 📝 **Write tech blogs** about development tools and workflows - we provide content writing support
- 🌟 **Join the ecosystem** - committed to supporting open source and the (golang) development scene

**Have Fun Coding with this package!** 🎉🎉🎉

<!-- TEMPLATE (EN) END: STANDARD PROJECT FOOTER -->

---

## GitHub Stars

[![Stargazers](https://starchart.cc/yylego/tint.svg?variant=adaptive)](https://starchart.cc/yylego/tint)
