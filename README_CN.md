# go-mcp-common

[English](README.md) | 中文

MCP Server 公共模块，为 Go 实现的 MCP 服务器提供统一的入站鉴权能力。

## 解决什么问题

企业内部往往会运行多个 MCP Server（kafka-mcp、elasticsearch-mcp、thanos-mcp、kibana-mcp……），每个都需要验证调用方身份。鉴权的**机制**——Basic Auth、Bearer Token、token 脱敏、用户名提取——在所有 server 中完全一致，不同的只是各自的凭据。

`go-mcp-common` 将这套共性机制抽成一个独立 Go 模块。修一次 bug、加一种认证方式，所有 server 升级依赖即可生效。

> 每个 MCP Server 维护自己独立的 `serverauth.Config`，通过某个 server 的鉴权**不代表**能访问其他 server。

## 安装

```bash
go get github.com/zuoyangs/go-mcp-common
```

## 快速上手

```go
import "github.com/zuoyangs/go-mcp-common/serverauth"

// 1. 在你的 server 配置中嵌入 Config
type ServerConfig struct {
    Endpoint string
    Port     int
    Auth     serverauth.Config `yaml:"auth"`
}

// 2. 验证入站请求
func handler(w http.ResponseWriter, r *http.Request) {
    authHeader := r.Header.Get("Authorization")

    if !cfg.Auth.ValidateAuth(authHeader) {
        http.Error(w, "Unauthorized", http.StatusUnauthorized)
        return
    }

    username := cfg.Auth.ExtractUsername(authHeader)
    log.Printf("请求来自 %s", username)
}
```

## YAML 配置示例

```yaml
auth:
  enabled: true
  token: "全局共享token"              # 全局 Bearer Token
  users:
    - username: admin
      password: s3cret
      token: "admin专属token"         # 用户级 Bearer Token
    - username: readonly
      password: readonly123
```

`enabled: false`（或不配置）时所有请求直接放行，方便本地开发。

## API 参考

### 类型

| 类型 | 说明 |
|------|------|
| `serverauth.Config` | 鉴权配置，嵌入到你的 server 配置结构体中 |
| `serverauth.User` | 用户条目：用户名、密码、可选的 Bearer Token |

### Config 方法

| 方法 | 说明 |
|------|------|
| `ValidateAuth(authHeader string) bool` | 验证 `Authorization` 请求头，支持 `Basic` 和 `Bearer`。鉴权关闭时返回 `true` |
| `ExtractUsername(authHeader string) string` | 从请求头提取用户名。空 header 返回 `"anonymous"`，无法识别返回 `"unknown"` |

### 包级函数

| 函数 | 说明 |
|------|------|
| `ExtractBearerToken(authHeader string) string` | 从 `Bearer <token>` 头中提取原始 token |
| `MaskToken(token string) string` | token 脱敏，用于安全日志输出：`"abcd...wxyz"` |

## 支持的认证方式

| 方式 | Header 格式 | 验证逻辑 |
|------|------------|----------|
| Basic Auth | `Basic <base64(user:pass)>` | 匹配 `Users` 列表中的用户名和密码 |
| Bearer Token | `Bearer <token>` | 匹配全局 `Token` 或用户级 `Token` |
| 无认证 | — | `enabled: false` 时所有请求放行 |

## 项目结构

```
go-mcp-common/
├── serverauth/
│   └── serverauth.go   // 全部鉴权逻辑
├── go.mod
├── README.md           // English
└── README_CN.md        // 中文
```

## 设计原则

- **只做一件事** — MCP Server 的入站请求鉴权
- **零第三方依赖** — 纯 Go 标准库实现
- **各 server 独立** — 凭据不跨 server 共享
- **向后兼容** — 新增认证方式不影响已有逻辑

## License

MIT

