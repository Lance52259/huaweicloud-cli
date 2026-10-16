# ExportTopSqlTrendDetails

TopSQL开关打开后，导出SQL执行耗时区间数据。该功能仅支持付费实例。查询时间间隔最长六小时。

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/top-sql-trend`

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
  --node_id
    optional    string    query    节点ID。
```

## 请求示例

1. 执行 `hcloud DAS ExportTopSqlTrendDetails --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DAS ExportTopSqlTrendDetails --skeleton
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
    "node_id": "value",
    "start_at": 1
  }
}
```

```bash
hcloud DAS ExportTopSqlTrendDetails --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  interval_millis
    integer    返回列表两个时间点之间的时间间隔。总查询时长一小时之内间隔10s，一小时到六小时范围内间隔60s。单位为毫秒。
  top_sql_trend_items.[N].execute_at
    integer    执行时间点，毫秒时间戳。表示统计数据的时间范围为execute_at到execute_at + interval_millis。
  top_sql_trend_items.[N].query_time_in_100ms
    integer    执行耗时小于100ms。
  top_sql_trend_items.[N].query_time_in_500ms
    integer    执行耗时100ms-500ms。
  top_sql_trend_items.[N].query_time_in_1s
    integer    执行耗时500ms-1000ms
  top_sql_trend_items.[N].query_time_over_1s
    integer    执行耗时大于1000ms。
  total_count
    integer    耗时区间数据总数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "interval_millis": 10000,
  "top_sql_trend_items": [
    {
      "execute_at": 1666702330000,
      "query_time_in_100ms": 3,
      "query_time_in_1s": 0,
      "query_time_in_500ms": 0,
      "query_time_over_1s": 1
    },
    {
      "execute_at": 1666702340000,
      "query_time_in_100ms": 2,
      "query_time_in_1s": 0,
      "query_time_in_500ms": 0,
      "query_time_over_1s": 2
    }
  ],
  "total_count": 2
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
