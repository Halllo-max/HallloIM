# 配置管理方案说明

## 问题背景

在 go-zero 框架中，`goctl` 生成的 `routes.go` 文件会引用 `serverCtx.Config` 中的特定字段（如 `Auth.AccessSecret`）。如果随意修改 `api/internal/config` 结构，会导致 routes.go 编译错误。

## 解决方案

采用**混合配置策略**，既保持 go-zero 兼容性，又能实现配置统一管理：

### 1. 配置结构设计

```
configs/                  # 配置文件目录
  ├── base.yaml           # 基础配置（MySQL、Redis等）
  ├── user-api.yaml       # 各服务独立配置
  └── message-api.yaml
  
pkg/config/               # 统一配置定义
  ├── config.go           # 配置结构体
  └── loader.go           # 配置加载工具
  
cmd/*/api/internal/config/ # 各服务本地配置
  └── config.go           # go-zero 兼容的配置结构
```

### 2. 配置兼容性原则

**保持 routes.go 兼容**：
- 每个 API 服务保留 `internal/config/config.go`
- 必须包含 `Auth` 字段用于 JWT 中间件
- 配置结构嵌入 `rest.RestConf`

**示例配置结构**：
```go
type Config struct {
    rest.RestConf           // go-zero 必需
    Auth struct {           // routes.go 依赖
        AccessSecret string
        AccessExpire int64
    }
    MySQL struct {          // 简化的数据库配置
        DataSource string
    }
    Redis struct {          // 简化的 Redis 配置
        Host string
        Pass string
        DB   int
    }
}
```

### 3. 使用方式

**API 服务配置文件** (`cmd/user/api/etc/user-api.yaml`):
```yaml
Name: user-api
Host: 0.0.0.0
Port: 8001

Auth:
  AccessSecret: your-secret
  AccessExpire: 86400

MySQL:
  DataSource: user:pass@tcp(localhost:3306)/db?charset=utf8mb4

Redis:
  Host: localhost:6379
  Pass: ""
  DB: 0
```

**RPC 服务配置** 可以直接使用 `pkg/config.RPCConfig`，因为 RPC 服务没有 routes.go 的限制。

### 4. 迁移指南

**现有项目迁移**：
1. 保持现有 `internal/config` 不变
2. 逐步添加需要的字段（MySQL、Redis 等）
3. 使用统一配置加载工具

**新服务创建**：
1. 复制现有服务的配置结构
2. 根据需要调整字段
3. 更新配置文件

### 5. 最佳实践

**配置验证**：
```bash
# 编译验证配置正确性
go build ./cmd/user/api
go build ./cmd/message/api
```

**配置管理**：
- 敏感信息使用环境变量
- 不同环境使用不同配置文件
- 配置文件加入版本控制（除密码外）

**避免的问题**：
- ❌ 修改 `internal/config` 后忘记检查 routes.go
- ❌ 在配置中使用 go-zero 不认识的字段名
- ❌ 删除 `Auth` 字段导致 JWT 中间件失效

**推荐做法**：
- ✅ 配置修改后立即编译验证
- ✅ 使用类型安全的配置结构
- ✅ 统一的配置加载和验证机制

## 总结

这个方案在保持 go-zero 原生兼容性的前提下，实现了配置的统一管理。关键是理解 go-zero 的限制，在不破坏框架约定的前提下进行优化。