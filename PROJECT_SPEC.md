# 信号档案服务

## 项目目标
信号档案服务为野外科研团队提供一套本地可运行的观测记录归档 API。团队可以提交带有来源、时间、地点和标签的观测记录，按条件检索记录，经过复核后导出给后续分析工具。系统只依赖内存，不连接外部在线服务。

## 用户角色
- 采集员：提交观测记录并补充标签。
- 复核员：检查记录内容并推进复核状态。
- 分析员：按时间、地点和标签筛选记录并导出归档包。

## 核心实体
- SignalRecord：一条观测记录，包含唯一标识、标题、摘要、来源、地点、观测时间和标签。
- ReviewCase：记录的复核状态、意见与操作者。
- SearchQuery：对来源、地点、标签、时间范围和状态的组合筛选。
- ArchiveBundle：导出时的记录集合与生成时间。

## 业务流程
- id: ingest-record；name: 提交观测记录；actor: 采集员；entry: POST /v1/records；steps: 校验字段与标签, 写入内存档案；success: 返回带 ID 的待复核记录；failure: 字段缺失或重复 ID 时返回可读错误；verification: 通过 API 集成测试确认记录可检索。
- id: search-records；name: 检索观测记录；actor: 分析员；entry: GET /v1/records；steps: 解析筛选条件, 稳定排序并返回分页结果；success: 返回符合条件的记录和总数；failure: 时间范围非法时返回 400；verification: 组合来源、标签和状态筛选进行验证。
- id: review-record；name: 复核观测记录；actor: 复核员；entry: POST /v1/records/{id}/review；steps: 读取待复核记录, 写入通过或退回决定；success: 记录状态更新并保留意见；failure: 记录不存在或状态冲突时返回错误；verification: 通过状态流转和重复复核测试确认规则。
- id: export-archive；name: 导出档案包；actor: 分析员；entry: GET /v1/archive/export；steps: 快照符合条件的记录, 编码为 JSONL；success: 返回可下载的归档内容；failure: 无记录时返回 404；verification: 检查导出内容、响应头和快照一致性。

## 状态与规则
新记录初始为 pending。只有 pending 可以被批准或退回；退回记录可以重新提交复核，批准记录不可回退。标签去重并按字典序保存。搜索结果按观测时间降序、ID 升序排列。导出必须使用一次性快照，不能因为并发写入返回半条记录。

## 接口与验证
服务默认监听 127.0.0.1:18081。GET /healthz 返回 healthy。POST /v1/records 创建记录，GET /v1/records 检索，POST /v1/records/{id}/review 复核，GET /v1/archive/export 导出 JSONL。公开单元测试覆盖领域校验、内存存储、服务层和 HTTP 编码；运行审计会真实启动服务并访问健康、创建、检索、复核与导出流程。
