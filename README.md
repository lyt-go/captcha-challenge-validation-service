# 验证码服务（captcha-service）

验证码生成与校验服务，管理验证码、场景、校验记录、频控规则与黑白名单。

服务内部还实现了验证码投递的取消传播、状态快照、错误重试、可选策略、批量资源租约、构建恢复、异步记录、重试调度、提交审计、请求对象复用和批量结果收集，用于保证并发请求之间的生命周期与数据所有权隔离。

> 纯 Go 标准库实现（net/http + 标准库），零第三方依赖，开箱即跑。

## 运行

```bash
go run ./cmd/server
```

环境变量：`PORT`（默认 8080）、`ADDR`（覆盖监听地址）、`MAX_PAGE_SIZE`（默认 100）、`LOG_LEVEL`（debug/info/warn/error）。

## 统一响应格式

```json
{"code":0,"message":"ok","data":...}
```
错误映射：校验失败 400、不存在 404、冲突 409、其他 500。

## API 一览

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | /api/stats/overview | 全局概览统计 |
| POST | /api/captchas | 创建验证码 |
| GET | /api/captchas | 分页查询验证码 |
| GET | /api/captchas/{id} | 查询单个验证码 |
| PUT | /api/captchas/{id} | 更新验证码 |
| DELETE | /api/captchas/{id} | 删除验证码 |
| POST | /api/captchas/{id}/transition | 状态流转 |
| POST | /api/scenes | 创建场景 |
| GET | /api/scenes | 分页查询场景 |
| GET | /api/scenes/{id} | 查询单个场景 |
| PUT | /api/scenes/{id} | 更新场景 |
| DELETE | /api/scenes/{id} | 删除场景 |
| POST | /api/scenes/{id}/transition | 状态流转 |
| POST | /api/verify-logs | 创建校验记录 |
| GET | /api/verify-logs | 分页查询校验记录 |
| GET | /api/verify-logs/{id} | 查询单个校验记录 |
| PUT | /api/verify-logs/{id} | 更新校验记录 |
| DELETE | /api/verify-logs/{id} | 删除校验记录 |
| POST | /api/rate-rules | 创建频控规则 |
| GET | /api/rate-rules | 分页查询频控规则 |
| GET | /api/rate-rules/{id} | 查询单个频控规则 |
| PUT | /api/rate-rules/{id} | 更新频控规则 |
| DELETE | /api/rate-rules/{id} | 删除频控规则 |
| POST | /api/rate-rules/{id}/transition | 状态流转 |
| POST | /api/blacklist | 创建黑名单 |
| GET | /api/blacklist | 分页查询黑名单 |
| GET | /api/blacklist/{id} | 查询单个黑名单 |
| PUT | /api/blacklist/{id} | 更新黑名单 |
| DELETE | /api/blacklist/{id} | 删除黑名单 |
| POST | /api/blacklist/{id}/transition | 状态流转 |
| POST | /api/whitelist | 创建白名单 |
| GET | /api/whitelist | 分页查询白名单 |
| GET | /api/whitelist/{id} | 查询单个白名单 |
| PUT | /api/whitelist/{id} | 更新白名单 |
| DELETE | /api/whitelist/{id} | 删除白名单 |
| POST | /api/whitelist/{id}/transition | 状态流转 |

## 领域实体

- **验证码**（Captcha）：场景ID、验证码值、目标(手机/邮箱)、尝试次数
  - 状态：unused/used/expired
- **场景**（Scene）：编码、名称、描述、有效期(秒)、码长度
  - 状态：active/disabled
  - 唯一约束：Code
- **校验记录**（VerifyLog）：验证码ID、场景ID、目标、错误信息
- **频控规则**（RateRule）：场景ID、窗口(秒)、最大次数
  - 状态：enabled/disabled
- **黑名单**（Blacklist）：目标、原因
  - 状态：active/expired
  - 唯一约束：Target
- **白名单**（Whitelist）：目标、备注
  - 状态：active/disabled
  - 唯一约束：Target

## 项目结构

```
origin/
├── cmd/server/main.go        # 入口
├── internal/
│   ├── app/ config/ model/ store/ service/ handler/
└── pkg/ httpx/ idgen/ logger/
```
