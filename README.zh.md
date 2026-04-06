[![GitHub Workflow Status (branch)](https://img.shields.io/github/actions/workflow/status/yylego/randx/release.yml?branch=main&label=BUILD)](https://github.com/yylego/randx/actions/workflows/release.yml?query=branch%3Amain)
[![GoDoc](https://pkg.go.dev/badge/github.com/yylego/randx)](https://pkg.go.dev/github.com/yylego/randx)
[![Coverage Status](https://img.shields.io/coveralls/github/yylego/randx/main.svg)](https://coveralls.io/github/yylego/randx?branch=main)
[![Supported Go Versions](https://img.shields.io/badge/Go-1.24%2C%201.25-lightgrey.svg)](https://go.dev/)
[![GitHub Release](https://img.shields.io/github/release/yylego/randx.svg)](https://github.com/yylego/randx/releases)
[![Go Report Card](https://goreportcard.com/badge/github.com/yylego/randx)](https://goreportcard.com/report/github.com/yylego/randx)

# randx

便捷的 Go 随机数生成函数，覆盖整数、浮点数、布尔值、时间间隔、字符串和切片。

---

<!-- TEMPLATE (ZH) BEGIN: LANGUAGE NAVIGATION -->

## 英文文档

[ENGLISH README](README.md)

<!-- TEMPLATE (ZH) END: LANGUAGE NAVIGATION -->

## 核心特性

🎲 **范围随机数**: 在给定范围内生成随机 int、int64、uint64、float64
⏱️ **随机时间间隔**: 在两个时间边界之间生成随机 time.Duration
🔤 **字符串生成**: 从可自定义的字符集生成随机字符串（数字、十六进制、字母等）
🔀 **随机打乱**: 打乱字符串和切片
🎯 **布尔与概率**: 支持配置概率的随机布尔值
📋 **泛型选择**: 使用泛型从任意切片中随机选取元素

---

## 安装

```bash
go get github.com/yylego/randx
```

---

## 快速开始

```go
package main

import (
	"fmt"

	"github.com/yylego/randx"
)

func main() {
	// 在 [10, 20) 范围内生成随机整数
	fmt.Println(randx.IntBetween(10, 20))

	// 随机布尔值
	fmt.Println(randx.Boolean())

	// 生成 16 位字母数字随机字符串
	fmt.Println(randx.AlphaDigits.New(16))

	// 从切片中随机选取一个元素
	fruits := []string{"apple", "banana", "orange", "grape"}
	fmt.Println(randx.Choose(fruits))
}
```

---

## API 参考

### 数值函数

| 函数 | 说明 |
| --- | --- |
| `IntBetween(a, b int) int` | [min, max) 范围内的随机整数 |
| `Int64Between(a, b int64) int64` | [min, max) 范围内的随机 int64 |
| `Uint64Between(a, b uint64) uint64` | [min, max) 范围内的随机 uint64 |
| `Float64Between(a, b float64) float64` | [min, max) 范围内的随机浮点数 |
| `IntSign() int` | 随机返回 +1 或 -1 |
| `IntPerm(n int) []int` | [0, n) 的随机排列 |

### 布尔函数

| 函数 | 说明 |
| --- | --- |
| `Boolean() bool` | 50/50 随机布尔值 |
| `RateBoolean(n, v int) bool` | 以 v/n 的概率返回 true |
| `PercentBoolean(v int) bool` | 以 v% 的概率返回 true |

### 时间间隔函数

| 函数 | 说明 |
| --- | --- |
| `DurationBetween(a, b time.Duration)` | [a, b) 范围内的随机时间间隔 |
| `SecondsBetween(a, b int)` | 随机秒数 |
| `MillisBetween(a, b int)` | 随机毫秒数 |
| `MicrosBetween(a, b int)` | 随机微秒数 |
| `MinutesBetween(a, b int)` | 随机分钟数 |

### 字符串与切片函数

| 函数 | 说明 |
| --- | --- |
| `GenChars.New(size int) string` | 从字符集生成随机字符串 |
| `GenChars.Shuffle() string` | 打乱字符集字符 |
| `ShuffleString(s string) string` | 打乱字符串 |
| `ShuffleSlice[T](a []T)` | 原地打乱切片 |
| `Choose[T](a []T) T` | 随机选取一个元素 |

### 预定义字符集

| 常量 | 字符 |
| --- | --- |
| `Digits` | `0123456789` |
| `HexDigits` | `0123456789ABCDEF` |
| `Lowercase` | `abcdefghijklmnopqrstuvwxyz` |
| `Uppercase` | `ABCDEFGHIJKLMNOPQRSTUVWXYZ` |
| `Alphabet` | `A-Z` + `a-z` |
| `AlphaDigits` | `A-Z` + `a-z` + `0-9` |

---

<!-- TEMPLATE (ZH) BEGIN: STANDARD PROJECT FOOTER -->

## 📄 许可证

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

[![Stargazers](https://starchart.cc/yylego/randx.svg?variant=adaptive)](https://starchart.cc/yylego/randx)
