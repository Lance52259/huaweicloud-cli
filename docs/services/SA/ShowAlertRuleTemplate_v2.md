# ShowAlertRuleTemplate

List alert rule templates

- 云服务：SA（SA）
- 接口版本：v2
- 请求方式：`GET /v1/{{project_id}}/workspaces/{{workspace_id}}/siem/alert-rules/templates/{{template_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --template_id
    required    string    path    template_id
  --workspace_id
    required    string    path    workspace_id
```

## 请求示例

```bash
hcloud SA ShowAlertRuleTemplate/v2 --cli-profile=profileName --project_id=value --template_id=value --workspace_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  custom_properties
    object    custom_properties
  custom_properties.{*}
    string    -
  data_source
    string    data_source
  event_grouping
    boolean    event_grouping
  query
    string    query
  query_type
    string    query_type. SQL, CBSL.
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
  template_id
    string    template_id
  template_name
    string    template_name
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
  update_time
    integer    update_time
  version
    string    version
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "accumulated_times": 1,
  "custom_properties": {
    "maintainer": "isap",
    "references": "https://localhost/references"
  },
  "data_source": "sec_hss_vul",
  "event_grouping": true,
  "query": "* | select status, count(*) as count group by status",
  "query_type": "SQL",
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
  "template_id": "443a0117-1aa4-4595-ad4a-796fad4d4950",
  "template_name": "Alert rule template",
  "triggers": [
    {
      "accumulated_times": 1,
      "expression": 10,
      "mode": "COUNT",
      "operator": "GT",
      "severity": "TIPS"
    }
  ],
  "update_time": 1665221214,
  "version": "1.0.0"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
