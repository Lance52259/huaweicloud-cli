# UpdateAlertRule

Update alert rule

- 云服务：SA（SA）
- 接口版本：v2
- 请求方式：`PUT /v1/{{project_id}}/workspaces/{{workspace_id}}/siem/alert-rules/{{rule_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --rule_id
    required    string    path    rule_id
  --workspace_id
    required    string    path    workspace_id
  --accumulated_times
    optional    integer    body    accumulated_times
  --alert_type.{*}
    optional    string    body    alert_type
  --custom_properties.{*}
    optional    string    body    custom_properties
  --description
    optional    string    body    description
  --event_grouping
    optional    boolean    body    event_grouping
  --query
    optional    string    body    query
  --query_type
    optional    string    body    query_type. SQL, CBSL.
  --rule_name
    optional    string    body    rule_name
  --schedule.delay_interval
    optional    integer    body    delay_interval
  --schedule.frequency_interval
    optional    integer    body    frequency_interval
  --schedule.frequency_unit
    optional    string    body    frequency_unit. MINUTE, HOUR, DAY.
  --schedule.overtime_interval
    optional    integer    body    overtime_interval
  --schedule.period_interval
    optional    integer    body    frequency_interval
  --schedule.period_unit
    optional    string    body    period_unit. MINUTE, HOUR, DAY.
  --severity
    optional    string    body    severity. TIPS, LOW, MEDIUM, HIGH, FATAL
  --simulation
    optional    boolean    body    simulation
  --status
    optional    string    body    status. ENABLED, DISABLED
  --suppression
    optional    boolean    body    suppression
  --triggers.[N].accumulated_times
    optional    integer    body    accumulated_times
  --triggers.[N].expression
    optional    string    body    expression
  --triggers.[N].mode
    optional    string    body    mode. COUNT.
  --triggers.[N].operator
    optional    string    body    operator. EQ equal, NE not equal, GT greater than, LT less than.
  --triggers.[N].severity
    optional    string    body    severity. TIPS, LOW, MEDIUM, HIGH, FATAL
```

## 请求示例

1. 执行 `hcloud SA UpdateAlertRule/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SA UpdateAlertRule/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "accumulated_times": 1,
    "alert_type": {
      "{*}": "value"
    },
    "custom_properties": {
      "{*}": "value"
    },
    "description": "value",
    "event_grouping": true,
    "query": "value",
    "query_type": "value",
    "rule_name": "value",
    "schedule": {
      "delay_interval": 1,
      "frequency_interval": 1,
      "frequency_unit": "value",
      "overtime_interval": 1,
      "period_interval": 1,
      "period_unit": "value"
    },
    "severity": "value",
    "simulation": true,
    "status": "value",
    "suppression": true,
    "triggers": [
      {
        "accumulated_times": 1,
        "expression": "value",
        "mode": "value",
        "operator": "value",
        "severity": "value"
      }
    ]
  },
  "path": {
    "project_id": "value",
    "rule_id": "value",
    "workspace_id": "value"
  }
}
```

```bash
hcloud SA UpdateAlertRule/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  accumulated_times
    integer    accumulated_times
  create_by
    string    create_by
  create_time
    integer    create_time
  custom_properties
    object    custom_properties
  custom_properties.{*}
    string    -
  delete_time
    integer    delete_time
  event_grouping
    boolean    event_grouping
  pipe_id
    string    pipe_id
  pipe_name
    string    pipe_name
  query
    string    query
  query_type
    string    query_type. SQL, CBSL.
  rule_id
    string    rule_id
  rule_name
    string    rule_name
  schedule
    string    -
  schedule.delay_interval
    integer    delay_interval
  schedule.frequency_interval
    integer    frequency_interval
  schedule.frequency_unit
    string    frequency_unit. MINUTE, HOUR, DAY.
  schedule.overtime_interval
    integer    overtime_interval
  schedule.period_interval
    integer    frequency_interval
  schedule.period_unit
    string    period_unit. MINUTE, HOUR, DAY.
  severity
    string    severity. TIPS, LOW, MEDIUM, HIGH, FATAL
  status
    string    status. ENABLED, DISABLED
  triggers
    array    triggers
  triggers.accumulated_times
    integer    accumulated_times
  triggers.expression
    string    expression
  triggers.mode
    string    mode. COUNT.
  triggers.operator
    string    operator. EQ equal, NE not equal, GT greater than, LT less than.
  triggers.severity
    string    severity. TIPS, LOW, MEDIUM, HIGH, FATAL
  update_by
    string    update_by
  update_time
    integer    update_time
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "accumulated_times": 1,
  "create_by": "582dd19dd99d4505a1d7929dc943b169",
  "create_time": 1665221214,
  "custom_properties": {
    "maintainer": "isap",
    "references": "https://localhost/references"
  },
  "delete_time": 0,
  "event_grouping": true,
  "pipe_id": "772fb35b-83bc-46c9-a0b1-ebe31070a889",
  "query": "* | select status, count(*) as count group by status",
  "query_type": "SQL",
  "rule_id": "443a0117-1aa4-4595-ad4a-796fad4d4950",
  "rule_name": "Alert rule",
  "schedule": {
    "delay_interval": 2,
    "frequency_interval": 5,
    "frequency_unit": "MINUTE",
    "overtime_interval": 10,
    "period_interval": 5,
    "period_unit": "MINUTE"
  },
  "severity": "TIPS",
  "status": "ENABLED",
  "triggers": [
    {
      "accumulated_times": 1,
      "expression": 10,
      "mode": "COUNT",
      "operator": "GT",
      "severity": "TIPS"
    }
  ],
  "update_by": "582dd19dd99d4505a1d7929dc943b169",
  "update_time": 1665221214
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
