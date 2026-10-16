# ShowReportSummaryData

查询指定租户下的指定报告的摘要类数据

- 云服务：BCC（BCC）
- 接口版本：v1
- 请求方式：`GET /v1/{{domain_id}}/reports/{{report_id}}/summary-data`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_id
    required    string    path    租户ID
  --report_id
    required    string    path    报告ID
  --data_item_name
    required    string    query    数据项名称，取值范围：task-status-pie,task-type-pie,task-status-region-column,task-trend-curve,resource-protection-pie,resource-compliance-pie,resource-protection-region-column,resource-compliance-region-column,resource-trend-curve
```

## 请求示例

```bash
hcloud BCC ShowReportSummaryData --cli-profile=profileName --domain_id=value --report_id=value --data_item_name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data_item_name
    string    数据项名称，例如task-status-pie
  data_length
    integer    数据点个数，例如10
  dimension_name
    string    数据维度名称，例如区域、日期、任务类型、资源类型
  dimension_data.[N]
    array<string>    数据维度取值，长度等于data_length，例如["success","failed","skipped"]，["202401","202402","202403']
  value_name.[N]
    array<string>    数据取值名称，例如[任务数量、任务成功率，资源数量、资源保护率、资源合规率
  value_data.[N].[N]
    array<number>    某个点的数据取值，例如某一天的数据取值
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_item_name": "string",
  "data_length": 0,
  "dimension_data": [
    "string"
  ],
  "dimension_name": "string",
  "value_data": [
    [
      0
    ]
  ],
  "value_name": [
    "string"
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
