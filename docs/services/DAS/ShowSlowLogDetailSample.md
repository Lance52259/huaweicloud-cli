# ShowSlowLogDetailSample

获取指定SQL模板的慢日志明细样例

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/slow-log/get-slow-log-detail-sample`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID
  --end_time
    required    integer    query    结束时间（Unix timestamp），单位：毫秒
  --sql_template_id
    required    string    query    SQL模板ID
  --start_time
    required    integer    query    开始时间（Unix timestamp），单位：毫秒
  --db_name
    optional    string    query    数据库名称
  --with_db
    optional    string    query    是否需要数据库名
```

## 请求示例

1. 执行 `hcloud DAS ShowSlowLogDetailSample --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DAS ShowSlowLogDetailSample --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "db_name": "value",
    "end_time": 1,
    "sql_template_id": "value",
    "start_time": 1,
    "with_db": "value"
  }
}
```

```bash
hcloud DAS ShowSlowLogDetailSample --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  sample.occurrence_time
    integer    执行时间(sqlserver、mongodb：结束时间；其他引擎：开始时间)（Unix timestamp），单位：毫秒
  sample.sql_template_id
    string    SQL模板ID
  sample.original_sql
    string    原始SQL语句
  sample.db_name
    string    数据库名
  sample.client
    string    客户端
  sample.user
    string    用户
  sample.execute_time
    number    执行耗时（秒）
  sample.lock_wait_time
    number    锁等待耗时（秒）
  sample.rows_examined
    integer    扫描行数
  sample.rows_sent
    integer    返回行数
  sample.tunable
    boolean    是否可诊断优化
  sample.end_time
    integer    sqlserver：执行完成时间（Unix timestamp），单位：毫秒
  sample.app_name
    string    sqlserver：应用名
  sample.rows_affected
    integer    sqlserver：影响行数
  sample.cpu_time
    number    sqlserver：CPU耗时（ms）
  sample.logical_reads
    integer    sqlserver：IO逻辑读
  sample.physical_reads
    integer    sqlserver：IO物理读
  sample.writes
    integer    sqlserver：IO写
  sample.sql_type
    string    SQL操作类型
  sample.collection
    string    mongodb：数据库表
  sample.key_examined
    integer    mongodb：扫描索引数
  sample.node_id
    string    节点ID
  sample.node_name
    string    节点名称
  sample.killed
    string    执行状态
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
