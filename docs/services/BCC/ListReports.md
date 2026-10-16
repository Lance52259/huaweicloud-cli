# ListReports

查询报告列表

- 云服务：BCC（BCC）
- 接口版本：v1
- 请求方式：`GET /v1/{{domain_id}}/reports`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_id
    required    string    path    账号ID
  --end_time
    optional    string    query    生成报告的截止时间，例如：2025-03-21T09:31:45Z。
  --limit
    optional    integer    query    单次查询的条数限制,取值范围(0,100]，默认值为10，用于限制结果数据条数。
  --marker
    optional    string    query    分页参数，通过上一个请求中返回的marker信息作为输入，获取当前页。
  --report_setting_id
    optional    string    query    报告配置id
  --start_time
    optional    string    query    生成报告的起始时间，例如：2025-03-20T09:31:45Z。
```

## 请求示例

1. 执行 `hcloud BCC ListReports --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud BCC ListReports --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "domain_id": "value"
  },
  "query": {
    "end_time": "value",
    "limit": 1,
    "marker": "value",
    "report_setting_id": "value",
    "start_time": "value"
  }
}
```

```bash
hcloud BCC ListReports --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    本次分页查询响应的报告条数
  next_marker
    string    下一页的marker
  reports.[N].report_id
    string    报告ID
  reports.[N].report_name
    string    报告名称
  reports.[N].report_generated_time
    string    报告生成时间
  reports.[N].report_setting_id
    string    报告配置ID
  reports.[N].report_setting_name
    string    报告配置名称
  reports.[N].report_template
    string    报告模板名称
  reports.[N].report_template_id
    string    报告模板ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 100,
  "next_marker": "string",
  "reports": [
    {
      "report_generated_time": "2025-03-20T09:31:45Z",
      "report_id": "aaaaaad35fff30c54c188d99",
      "report_name": "bcc-data-protection-report",
      "report_setting_id": "68483ad35fff30c54c1aaaaa",
      "report_setting_name": "backup-task-report-setting",
      "report_template": "TEAMPLATE.TASK",
      "report_template_id": "string"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
