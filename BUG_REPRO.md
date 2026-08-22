# BUG_REPRO

## 项目与标准命令
项目是 `signal-archive` 野外观测记录归档服务。标准构建命令：`go build ./...`。相关入口为 `POST /v1/records` 和 `POST /v1/records/{id}/review`。

## 环境构建与编译
在本项目的 Bug 环境执行 `go build ./...`，退出码为 0。Docker 当前平台构建和运行验证均成功。

## 故障触发步骤
1. 启动归档服务。
2. 对不存在的记录 ID 发送复核请求。
3. 使用已经提交过的记录 ID 再次提交创建请求。
4. 观察两次请求的 HTTP 状态码。

## 实际错误输出
不存在记录的复核请求返回 HTTP `400 Bad Request`；重复记录 ID 的创建请求也返回 HTTP `400 Bad Request`。

## 期望行为
不存在记录应返回 HTTP `404 Not Found`；重复记录 ID 应返回 HTTP `409 Conflict`。上层应能继续识别存储层的原始 sentinel error。
