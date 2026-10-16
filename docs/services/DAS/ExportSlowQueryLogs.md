# ExportSlowQueryLogs

DAS收集慢SQL开关打开后，一次性导出指定时间范围内的慢SQL数据，支持分页滚动获取。免费实例仅支持查看最近一小时数据。

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/slow-query-logs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    请求语言类型。
  --instance_id
    required    string    path    实例ID。
  --datastore_type
    required    string    query    数据库类型。支持MySQL、GaussDB(for MySQL)、PostgreSQL。
  --end_at
    required    integer    query    结束时间（Unix timestamp），单位：毫秒。
  --limit
    required    integer    query    每页记录数。最大为2000。
  --start_at
    required    integer    query    开始时间（Unix timestamp），单位：毫秒。
  --marker
    optional    string    query    指定一个标识符。获取第一页时不用赋值，获取下一页时取上页查询结果的返回值。
```

## 请求示例

1. 执行 `hcloud DAS ExportSlowQueryLogs --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DAS ExportSlowQueryLogs --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "datastore_type": "value",
    "end_at": 1,
    "limit": 1,
    "marker": "value",
    "start_at": 1
  }
}
```

```bash
hcloud DAS ExportSlowQueryLogs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  slow_logs.[N].sql
    string    SQL语句。
  slow_logs.[N].sql_template_id
    string    SQL模板ID。
  slow_logs.[N].database
    string    数据库名。
  slow_logs.[N].client
    string    客户端。
  slow_logs.[N].user
    string    用户。
  slow_logs.[N].execute_at
    integer    执行开始时间（Unix timestamp），单位：毫秒。
  slow_logs.[N].query_time
    number    执行耗时（秒）。
  slow_logs.[N].lock_time
    number    锁等待耗时（秒）。
  slow_logs.[N].rows_examined
    integer    扫描行数。
  slow_logs.[N].rows_sent
    integer    返回行数。
  next_marker
    string    获取下一页所需的标识符。marker仅在3分钟内有效。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "next_marker": "DXF1ZXJ5QW5kRmV0Y2gBAAAAAAAJr48WZERxYkx5Q2VRQS1LSXRrRWt0VEN1QQ==",
  "slow_logs": [
    {
      "client": "[100.79.0.248]",
      "database": "123",
      "execute_at": 1612343898000,
      "lock_time": 0,
      "query_time": 10.000158309936523,
      "rows_examined": 0,
      "rows_sent": 1,
      "sql": "SELECT sleep(10)\nLIMIT 0, 50;",
      "sql_template_id": "AAD913807ECE9C66",
      "user": "root[root]"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
