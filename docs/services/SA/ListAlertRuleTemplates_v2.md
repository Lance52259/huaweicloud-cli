# ListAlertRuleTemplates

List alert rule templates

- 云服务：SA（SA）
- 接口版本：v2
- 请求方式：`GET /v1/{{project_id}}/workspaces/{{workspace_id}}/siem/alert-rules/templates`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace_id
    required    string    path    workspace_id
  --limit
    required    integer    query    limit
  --offset
    required    integer    query    offset
  --severity.[N]
    optional    array<string>    query    severity. TIPS, LOW, MEDIUM, HIGH, FATAL
  --sort_dir
    optional    string    query    sort_dir. asc, desc
  --sort_key
    optional    string    query    sort_key
```

## 请求示例

1. 执行 `hcloud SA ListAlertRuleTemplates/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SA ListAlertRuleTemplates/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value",
    "workspace_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "severity.[N]": [
      "value1"
    ],
    "sort_dir": "value",
    "sort_key": "value"
  }
}
```

```bash
hcloud SA ListAlertRuleTemplates/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    total count
  records
    array    templates
  records.custom_properties
    object    custom_properties
  records.custom_properties.{*}
    string    -
  records.data_source
    string    data_source
  records.event_grouping
    boolean    event_grouping
  records.query
    string    query
  records.query_type
    string    query_type. SQL, CBSL.
  records.schedule
    string    -
  records.schedule.delay_interval
    integer    delay_interval
  records.schedule.frequency_interval
    integer    frequency_interval
  records.schedule.frequency_unit
    string    frequency_unit. MINUTE, HOUR, DAY.
  records.schedule.overtime_interval
    integer    overtime_interval
  records.schedule.period_interval
    integer    frequency_interval
  records.schedule.period_unit
    string    period_unit. MINUTE, HOUR, DAY.
  records.severity
    string    severity. TIPS, LOW, MEDIUM, HIGH, FATAL
  records.template_id
    string    template_id
  records.template_name
    string    template_name
  records.triggers
    array    triggers
  records.triggers.accumulated_times
    integer    accumulated_times
  records.triggers.expression
    string    expression
  records.triggers.mode
    string    mode. COUNT.
  records.triggers.operator
    string    operator. EQ equal, NE not equal, GT greater than, LT less than.
  records.triggers.severity
    string    severity. TIPS, LOW, MEDIUM, HIGH, FATAL
  records.update_time
    integer    update_time
  records.version
    string    version
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 0,
  "records": [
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
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
