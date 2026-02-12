# MemoryPlan 订阅定价系统 - 架构设计文档

## 核心结论

- **四层后端架构**（Repository → Service → Handler → Router）确保职责分离和可测试性
- **PostgreSQL + UUID 主键** 提供可靠的数据持久化，trigger 自动管理 updated_at
- **JWT 无状态认证** 简化水平扩展，token 有效期 24 小时
- **前端单页应用** 使用 Vite + React + Tailwind，通过 Nginx 反向代理连接后端
- **Docker Compose 一键部署**，含数据库自动初始化

## 数据库设计

### 核心表

| 表名 | 用途 | 关键字段 |
|------|------|---------|
| `plans` | 定价计划 | slug(唯一), price_monthly/yearly(分), is_custom |
| `plan_features` | 计划功能配额 | key(如 memos_limit), value, value_type |
| `users` | 用户 | email(唯一), password_hash(bcrypt) |
| `subscriptions` | 订阅关系 | status(active/canceled/...), billing_cycle, period |
| `quota_usage` | 配额使用追踪 | feature_key, used, limit(-1=无限), period |
| `payments` | 支付记录 | amount(分), status, external_id |

### 设计决策

1. **价格以分为单位存储** — 避免浮点精度问题
2. **quota_usage 按 period 隔离** — 每个计费周期独立追踪
3. **plan_features 使用 key-value 模式** — 灵活支持不同类型的功能配额
4. **级联删除** — plans 删除时自动清理 features

## 后端架构

```
HTTP Request → Middleware (Logger → RateLimit → CORS → Auth) → Handler → Service → Repository → PostgreSQL
```

### 中间件链

1. **Logger** — 记录请求方法、路径、状态码、延迟
2. **RateLimiter** — IP 维度限流，内存存储 + 定期清理
3. **CORS** — 允许前端开发端口跨域
4. **Auth** — Bearer token 验证，提取 user_id 到 context

### API 设计

- 统一响应格式：`{ success, data?, error?: { code, message }, meta? }`
- 公开端点：GET plans、POST auth/*、POST webhooks/*
- 受保护端点：订阅管理、配额追踪、计划 CRUD

## 前端架构

- **页面**：PricingPage（定价展示 + 对比 + 订阅流程）、DashboardPage（当前套餐 + 用量）
- **组件**：PricingCard、BillingToggle、ComparisonTable、SubscribeModal、QuotaCard、AuthModal
- **状态管理**：useAuth hook 管理认证状态（localStorage 持久化）
- **API 层**：统一 fetch 封装，自动附加 JWT token

## 部署方案

Docker Compose 三服务：
- `postgres` — 数据库，health check 就绪后启动后端
- `backend` — Go API，端口 8080
- `frontend` — Nginx 静态服务 + 反向代理，端口 3000
