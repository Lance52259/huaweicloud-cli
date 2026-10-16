# ExportSlowSqlTrendDetails

慢SQL开关打开后，导出慢SQL数量趋势。免费实例仅支持查看最近一小时数据。查询时间间隔最长一天。

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/slow-sql-trend`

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
    required    string    query    数据库类型。支持MySQL和GaussDB(for MySQL)。
  --end_at
    required    integer    query    结束时间（Unix timestamp），单位：毫秒。
  --start_at
    required    integer    query    开始时间（Unix timestamp），单位：毫秒。
  --limit
    optional    integer    query    每页记录数，默认为20，最大取值100。
  --node_id
    optional    string    query    节点ID。
  --offset
    optional    integer    query    偏移量。从第一条数据偏移offset条数据后开始查询，默认为0（偏移0条数据，表示从第一条数据开始查询），必须为数字，不能为负数。
```

## 请求示例

1. 执行 `hcloud DAS ExportSlowSqlTrendDetails --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DAS ExportSlowSqlTrendDetails --skeleton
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
    "node_id": "value",
    "offset": 1,
    "start_at": 1
  }
}
```

```bash
hcloud DAS ExportSlowSqlTrendDetails --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  slow_sql_trend_items.[N].timestamp
    integer    毫秒时间戳。表示统计数据的时间范围为timestamp到timestamp + interval_millis。
  slow_sql_trend_items.[N].slow_log_count
    integer    慢SQL数量。
  interval_millis
    integer    返回列表两个时间点之间的时间间隔。总查询时长3小时之内间隔1分钟，3小时到6小时范围内间隔5分钟，6小时到12小时范围内间隔30分钟，12小时以上间隔1小时。单位为毫秒。
  total_count
    integer    趋势数据总数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "interval_millis": 3600000,
  "slow_sql_trend_items": [
    {
      "slow_log_count": 10,
      "timestamp": 1719900000000
    },
    {
      "slow_log_count": 11,
      "timestamp": 1719903600000
    }
  ],
  "total_count": 2
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
