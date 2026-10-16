# ListBcsEvents

该接口用于查询BCS服务的事件、告警数据，可以指定查询时的过滤条件。

- 云服务：BCS（BCS）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/blockchains/{{blockchain_id}}/events`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --blockchain_id
    required    string    path    区块链服务id
  --type
    optional    string    query    查询类型。type=active_alert代表查询活动告警，type=history_alert代表查询历史告警。不传或者传其他值则返回指定查询条件的所有信息。
  --step
    required    integer    body    统计步长。毫秒数
  --time_range
    required    string    body    timeRange用于指标查询时间范围，主要用于解决客户端时间和服务端时间不一致情况下，查询最近N分钟的数据。另可用于精确查询某一段时间的数据。
  --metadata_relation.[N].key
    optional    string    body    指定查询字段的key，对应metadata里面的key
  --metadata_relation.[N].relation
    optional    string    body    该条件与其他条件的组合方式
  --metadata_relation.[N].value.[N]
    optional    array<string>    body    查询条件中指定key的值
  --search
    optional    string    body    模糊查询匹配字段，可以为空
  --sort.order
    optional    string    body    排序方式枚举值。asc代表正序，desc代表倒序
  --sort.order_by.[N]
    optional    array<string>    body    排序字段列表。会根据列表中定义顺序对返回列表最排序
```

## 请求示例

1. 执行 `hcloud BCS ListBcsEvents --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud BCS ListBcsEvents --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "metadata_relation": [
      {
        "key": "value",
        "relation": "value",
        "value": [
          {}
        ]
      }
    ],
    "search": "value",
    "sort": {
      "order": "value",
      "order_by": [
        {}
      ]
    },
    "step": 1,
    "time_range": "value"
  },
  "path": {
    "blockchain_id": "value",
    "project_id": "value"
  },
  "query": {
    "type": "value"
  }
}
```

```bash
hcloud BCS ListBcsEvents --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  metrics.[N].metric.namespace
    string    命名空间
  metrics.[N].metric.metricName
    string    指标名称
  metrics.[N].metric.dimensions.[N].name
    string    维度名称。
  metrics.[N].metric.dimensions.[N].value
    string    维度取值。
  metrics.[N].dataPoints.[N].timestamp
    integer    时间戳。
  metrics.[N].dataPoints.[N].unit
    string    指标单位。
  metrics.[N].dataPoints.[N].statistics.[N].statistic
    string    统计方式。
  metrics.[N].dataPoints.[N].statistics.[N].value
    number    统计结果。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "events": [
    {
      "annotations": {
        "alarm_fix_suggestion_zh_cn": "修复建议",
        "alarm_probableCause_zh_cn": "可能原因",
        "message": "告警详情"
      },
      "attach_rule": {},
      "ends_at": 0,
      "id": "6775161208461480000",
      "metadata": {
        "event_name": "test",
        "event_severity": "Major",
        "event_type": "alarm",
        "resource_id": "d2e2deba-797d-872f-516c-9f96870be67e",
        "resource_provider": "BCS",
        "resource_type": "blockchain"
      },
      "starts_at": 16377362908000,
      "timeout": 60000
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "BCS.4001108",
  "error_msg": "metric names is wrong"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "BCS.4010401",
  "error_msg": "Incorrect token or token resolution failed"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "BCS.4030403",
  "error_msg": "No permissions to request this method"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "BCS.4040404",
  "error_msg": "Not Found:the url is not found"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "BCS.5000500",
  "error_msg": "Internal Server Error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
