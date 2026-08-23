# BUG_REPRO

## 项目与标准命令
项目是 `signal-archive` 野外观测记录归档服务。标准构建命令：`go build ./...`。导出入口为 `GET /v1/archive/export`。

## 环境构建与编译
在本项目的 Bug 环境执行 `go build ./...`，退出码为 0。Docker 当前平台构建和运行验证均成功。

## 故障触发步骤
1. 准备一条状态为 `pending` 的观测记录，以及一条已批准的记录。
2. 发起 `GET /v1/archive/export` 请求。
3. 解析返回的 JSONL 内容并查看响应头中的记录数量。

## 实际错误输出
导出 JSONL 中出现状态为 `pending` 的 `pending-1` 记录；尚未完成复核的记录被作为可发布内容返回。

## 期望行为
导出只应包含已通过或已退回的记录，不能泄露仍处于 `pending` 状态的记录，并应保留现有 JSONL 响应格式。
