# icu

[English](README.md)

ICU MessageFormat 的 Go 语言实现，用于国际化（i18n）消息格式化。

## 特性

- **ICU MessageFormat** - 完整支持 ICU 消息语法
- **数字格式化** - 小数、货币、百分比和科学计数法
- **日期时间格式化** - 多种日期时间样式，支持时区
- **复数规则** - 语言特定的复数形式
- **选择条件** - 条件消息选择
- **序数** - 第1、第2、第3 格式化
- **时长格式化** - 人类可读的时间段
- **多语言支持** - 默认支持 10+ 种语言，可通过自定义格式化器扩展

## 安装

```bash
go get go-slim.dev/icu
```

## 快速开始

```go
package main

import (
    "context"
    "fmt"
    "golang.org/x/text/language"
    "go-slim.dev/icu"
)

func main() {
    // 解析 ICU 消息
    msg, _ := icu.Parse("你好，{name}！")

    // 创建指定语言的渲染器
    renderer := icu.New(language.Chinese)

    // 使用变量渲染
    result, _ := renderer.Render(context.Background(), msg, map[string]any{
        "name": "世界",
    })

    fmt.Println(result) // 输出: 你好，世界！
}
```

## 消息语法

### 基本变量

```go
msg, _ := icu.Parse("你好，{name}！")
renderer.Render(ctx, msg, map[string]any{"name": "小明"})
// 输出: 你好，小明！
```

### 数字格式化

```go
// 小数
msg, _ := icu.Parse("价格：{price, number}")
renderer.Render(ctx, msg, map[string]any{"price": 1234.56})
// 输出: 价格：1,234.56

// 货币
msg, _ := icu.Parse("总计：{amount, number, style=currency currency=CNY}")
renderer.Render(ctx, msg, map[string]any{"amount": 99.99})
// 输出: 总计：¥99.99

// 百分比
msg, _ := icu.Parse("进度：{ratio, number, style=percent}")
renderer.Render(ctx, msg, map[string]any{"ratio": 0.75})
// 输出: 进度：75%
```

### 日期时间格式化

```go
import "time"

now := time.Now()

// 仅日期
msg, _ := icu.Parse("日期：{today, date, style=long}")
renderer.Render(ctx, msg, map[string]any{"today": now})
// 输出: 日期：2024年11月8日

// 仅时间
msg, _ := icu.Parse("时间：{now, time, style=short}")
renderer.Render(ctx, msg, map[string]any{"now": now})
// 输出: 时间：下午2:30

// 日期和时间
msg, _ := icu.Parse("时刻：{timestamp, date}")
renderer.Render(ctx, msg, map[string]any{"timestamp": now})
// 输出: 时刻：2024年11月8日 下午2:30

// 相对时间
msg, _ := icu.Parse("发布于：{created, date, type=relative}")
renderer.Render(ctx, msg, map[string]any{"created": time.Now().Add(-2 * time.Hour)})
// 输出: 发布于：2小时前
```

### 复数形式

```go
msg, _ := icu.Parse(
    "{count, plural, =0{没有项目} =1{一个项目} other{#个项目}}"
)

renderer.Render(ctx, msg, map[string]any{"count": 0})  // 没有项目
renderer.Render(ctx, msg, map[string]any{"count": 1})  // 一个项目
renderer.Render(ctx, msg, map[string]any{"count": 5})  // 5个项目
```

### 选择条件

```go
msg, _ := icu.Parse(
    "{gender, select, male{他} female{她} other{TA}} 说了你好。"
)

renderer.Render(ctx, msg, map[string]any{"gender": "male"})
// 输出: 他说了你好。

renderer.Render(ctx, msg, map[string]any{"gender": "female"})
// 输出: 她说了你好。
```

### 序数

```go
msg, _ := icu.Parse("你获得了第{place, ordinal}名！")

renderer.Render(ctx, msg, map[string]any{"place": 1})  // 你获得了第1名！
renderer.Render(ctx, msg, map[string]any{"place": 2})  // 你获得了第2名！
renderer.Render(ctx, msg, map[string]any{"place": 3})  // 你获得了第3名！
```

### 时长格式化

```go
import "time"

msg, _ := icu.Parse("时长：{elapsed, duration}")

renderer.Render(ctx, msg, map[string]any{"elapsed": 90 * time.Second})
// 输出: 时长：1分钟30秒

renderer.Render(ctx, msg, map[string]any{"elapsed": 3665 * time.Second})
// 输出: 时长：1小时1分钟5秒
```

## 高级用法

### 自定义格式化器

```go
// 注册自定义格式化器
renderer.Context().SetSpecialFormatter("custom", &MyFormatter{})

// 在消息中使用
msg, _ := icu.Parse("{value, custom}")
```

### 多语言支持

```go
// 英语
enRenderer := icu.New(language.English)
result, _ := enRenderer.Render(ctx, msg, vars)

// 中文
zhRenderer := icu.New(language.Chinese)
result, _ := zhRenderer.Render(ctx, msg, vars)

// 日语
jaRenderer := icu.New(language.Japanese)
result, _ := jaRenderer.Render(ctx, msg, vars)
```

### 数字格式化选项

```go
msg, _ := icu.Parse(`{num, number,
    style=decimal
    useGrouping=true
    minimumFractionDigits=2
    maximumFractionDigits=4
}`)
```

### 日期格式化选项

```go
msg, _ := icu.Parse(`{date, date,
    type=date
    style=full
    timeZone=Asia/Shanghai
}`)
```

## 内置语言支持

以下语言默认提供了格式化规则：

- `en` - 英语
- `zh` - 中文（简体）
- `ja` - 日语
- `ko` - 韩语
- `de` - 德语
- `fr` - 法语
- `es` - 西班牙语
- `it` - 意大利语
- `pt` - 葡萄牙语
- `ru` - 俄语

**注意：** 您可以通过实现自定义格式化器来支持更多语言。本库设计为可扩展的，不仅限于这些内置语言。

## 格式类型

| 类型       | 说明           | 示例                                    |
| ---------- | -------------- | --------------------------------------- |
| `number`   | 数字格式化     | `{count, number}`                       |
| `date`     | 日期时间格式化 | `{now, date}`                           |
| `time`     | 时间格式化     | `{now, time}`                           |
| `plural`   | 复数规则       | `{n, plural, one{项} other{项}}`        |
| `select`   | 选择器         | `{gender, select, male{他} female{她}}` |
| `ordinal`  | 序数           | `{place, ordinal}`                      |
| `duration` | 时长           | `{elapsed, duration}`                   |

## 数字样式

- `decimal` - 标准小数（默认）
- `currency` - 带符号的货币
- `percent` - 百分比
- `scientific` - 科学计数法

## 日期时间样式

- `short` - 最短格式（如 "11/8/24"）
- `medium` - 中等格式（默认）
- `long` - 长格式（如 "2024年11月8日"）
- `full` - 完整格式包含星期

## API 参考

### Parse

```go
func Parse(input string) (*ast.Message, error)
```

将 ICU 消息格式字符串解析为 AST。

### New

```go
func New(tag language.Tag) *Renderer
```

创建指定语言的渲染器。

### Renderer.Render

```go
func (r *Renderer) Render(ctx context.Context, msg *ast.Message, variables map[string]any) (string, error)
```

使用给定的变量渲染已解析的消息。

## 许可证

MIT
