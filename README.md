# mi18n

一个简单、轻量级的Go语言国际化库，支持多种翻译文件格式。

## 特性

- 🌍 支持多种语言翻译
- 📄 支持多种文件格式：JSON、YAML、TOML
- 🔒 并发安全，使用读写锁保护
- 🎯 支持模板变量替换
- 📦 支持从Context中获取语言信息
- 🚀 轻量级，零依赖外部运行时

## 安装

```bash
go get github.com/qq1060656096/mi18n
```

## 快速开始

### 1. 创建翻译文件

在项目中创建 `locale` 目录，并添加翻译文件：

**locale/zh.json**
```json
[
  {
    "id": "welcome",
    "translation": "欢迎"
  },
  {
    "id": "greeting",
    "translation": "你好，{{.Name}}！"
  }
]
```

**locale/en.json**
```json
[
  {
    "id": "welcome",
    "translation": "Welcome"
  },
  {
    "id": "greeting",
    "translation": "Hello, {{.Name}}!"
  }
]
```

### 2. 使用示例

```go
package main

import (
    "context"
    "fmt"
    "github.com/qq1060656096/mi18n"
)

func main() {
    // 创建i18n实例，指定翻译文件目录和默认语言
    i18n := mi18n.New("locale", "en")
    
    // 基本翻译
    fmt.Println(i18n.T("zh", "welcome", nil))        // 输出: 欢迎
    fmt.Println(i18n.T("en", "welcome", nil))        // 输出: Welcome
    
    // 带变量的翻译
    data := map[string]any{"Name": "张三"}
    fmt.Println(i18n.T("zh", "greeting", data))      // 输出: 你好，张三！
    
    // 使用Context进行翻译
    ctx := mi18n.WithLang(context.Background(), "zh")
    fmt.Println(i18n.TCtx(ctx, "welcome", nil))      // 输出: 欢迎
}
```

## 支持的文件格式

### JSON 格式
```json
[
  {
    "id": "hello",
    "translation": "Hello World"
  }
]
```

### YAML 格式
```yaml
- id: hello
  translation: Hello World
```

### TOML 格式
```toml
[[messages]]
id = "hello"
translation = "Hello World"
```

## 高级用法

### 模块化翻译文件

对于大型项目，建议将不同业务模块的翻译分别放在不同的文件中：

#### 项目结构示例
```
locale/
├── user/
│   ├── zh.json
│   └── en.json
├── order/
│   ├── zh.json
│   └── en.json
└── system/
    ├── zh.json
    └── en.json
```

#### 用户模块翻译文件

**locale/user/zh.json**
```json
[
  {
    "id": "user.login.success",
    "translation": "登录成功"
  },
  {
    "id": "user.register.email.exists",
    "translation": "邮箱已存在"
  },
  {
    "id": "user.profile.update.success",
    "translation": "个人资料更新成功"
  }
]
```

**locale/user/en.json**
```json
[
  {
    "id": "user.login.success",
    "translation": "Login successful"
  },
  {
    "id": "user.register.email.exists",
    "translation": "Email already exists"
  },
  {
    "id": "user.profile.update.success",
    "translation": "Profile updated successfully"
  }
]
```

#### 订单模块翻译文件

**locale/order/zh.json**
```json
[
  {
    "id": "order.created",
    "translation": "订单 {{.OrderID}} 创建成功"
  },
  {
    "id": "order.payment.success",
    "translation": "支付成功，金额：￥{{.Amount}}"
  },
  {
    "id": "order.shipped",
    "translation": "订单已发货，快递单号：{{.TrackingNumber}}"
  }
]
```

**locale/order/en.json**
```json
[
  {
    "id": "order.created",
    "translation": "Order {{.OrderID}} created successfully"
  },
  {
    "id": "order.payment.success",
    "translation": "Payment successful, amount: ${{.Amount}}"
  },
  {
    "id": "order.shipped",
    "translation": "Order shipped, tracking number: {{.TrackingNumber}}"
  }
]
```

#### 系统模块翻译文件

**locale/system/zh.json**
```json
[
  {
    "id": "system.error.internal",
    "translation": "系统内部错误"
  },
  {
    "id": "system.maintenance",
    "translation": "系统维护中，请稍后再试"
  },
  {
    "id": "system.permission.denied",
    "translation": "权限不足"
  }
]
```

**locale/system/en.json**
```json
[
  {
    "id": "system.error.internal",
    "translation": "Internal system error"
  },
  {
    "id": "system.maintenance",
    "translation": "System under maintenance, please try again later"
  },
  {
    "id": "system.permission.denied",
    "translation": "Permission denied"
  }
]
```

#### 使用示例

```go
package main

import (
    "context"
    "fmt"
    "github.com/qq1060656096/mi18n"
)

func main() {
    // 创建i18n实例，会自动加载locale目录下的所有翻译文件
    i18n := mi18n.New("locale", "zh")
    
    // 用户模块翻译
    fmt.Println(i18n.T("zh", "user.login.success", nil))
    // 输出: 登录成功
    
    // 订单模块翻译（带变量）
    orderData := map[string]any{
        "OrderID": "ORD-2024-001",
        "Amount": 99.99,
    }
    fmt.Println(i18n.T("en", "order.created", orderData))
    // 输出: Order ORD-2024-001 created successfully
    
    // 系统模块翻译
    fmt.Println(i18n.T("zh", "system.error.internal", nil))
    // 输出: 系统内部错误
    
    // 在Web应用中使用Context
    ctx := mi18n.WithLang(context.Background(), "en")
    fmt.Println(i18n.TCtx(ctx, "user.register.email.exists", nil))
    // 输出: Email already exists
}
```

### 翻译键命名规范

建议使用层级化的命名规范，格式为：`模块.子模块.功能.状态`

- `user.login.success` - 用户登录成功
- `order.payment.failed` - 订单支付失败
- `system.database.connection.error` - 系统数据库连接错误

这种命名方式的好处：
- 清晰的模块归属
- 易于维护和查找
- 避免键名冲突
- 便于团队协作

## API 文档

### mi18n.New(localeDir string, defaultLang string) *I18n

创建一个新的I18n实例。

- `localeDir`: 翻译文件目录路径
- `defaultLang`: 默认语言代码
- 返回: 初始化完成的I18n实例

### (i *I18n) T(lang, key string, data map[string]any) string

根据指定的语言和键获取翻译文本。

- `lang`: 目标语言代码，如果为空则使用默认语言
- `key`: 翻译键名
- `data`: 模板数据，用于替换翻译文本中的占位符
- 返回: 翻译后的文本，如果翻译失败则返回键名

### (i *I18n) TCtx(ctx context.Context, key string, data map[string]any) string

从context中获取语言信息并翻译文本。

- `ctx`: 包含语言信息的context
- `key`: 要翻译的文本键
- `data`: 模板变量
- 返回: 翻译后的文本

### Context 相关函数

#### mi18n.WithLang(ctx context.Context, lang string) context.Context

将语言信息写入context。

#### mi18n.Lang(ctx context.Context) string

从context中获取语言信息。

## 语言代码规范

支持标准的语言代码格式：
- `zh` - 中文
- `en` - 英语
- `zh-CN` - 会自动规范化为 `zh`
- `en-US` - 会自动规范化为 `en`

## 模板变量

翻译文本支持使用Go模板语法进行变量替换：

```json
{
  "id": "user_info",
  "translation": "用户：{{.Name}}，年龄：{{.Age}}"
}
```

```go
data := map[string]any{
    "Name": "张三",
    "Age": 25,
}
result := i18n.T("zh", "user_info", data)
// 输出: 用户：张三，年龄：25
```

## 并发安全

mi18n使用读写锁(`sync.RWMutex`)保证并发安全，可以在多个goroutine中安全使用。

## 测试

运行测试：

```bash
go test ./...
```

运行带覆盖率的测试：

```bash
go test -cover ./...
```

## 许可证

本项目采用 [Apache 许可证](LICENSE)。

## 贡献

欢迎提交Issue和Pull Request来改进这个项目。

## 依赖

- [github.com/nicksnyder/go-i18n/v2](https://github.com/nicksnyder/go-i18n) - 核心i18n功能
- [github.com/BurntSushi/toml](https://github.com/BurntSushi/toml) - TOML解析
- [gopkg.in/yaml.v3](https://gopkg.in/yaml.v3) - YAML解析
- [golang.org/x/text](https://golang.org/x/text) - 文本处理
