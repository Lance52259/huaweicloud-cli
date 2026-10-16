# ShowReport

查询报告详情

- 云服务：BCC（BCC）
- 接口版本：v1
- 请求方式：`GET /v1/{{domain_id}}/reports/{{report_id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_id
    required    string    path    账号ID
  --report_id
    required    string    path    报告ID
```

## 请求示例

```bash
hcloud BCC ShowReport --cli-profile=profileName --domain_id=value --report_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  report_download_url
    string    报告下载链接
  report_info.report_id
    string    报告ID
  report_info.report_name
    string    报告名称
  report_info.report_generated_time
    string    报告生成时间
  report_info.report_setting_id
    string    报告配置ID
  report_info.report_setting_name
    string    报告配置名称
  report_info.report_template
    string    报告模板名称
  report_info.report_template_id
    string    报告模板ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "report_download_url": "string",
  "report_info": {
    "report_generated_time": "2025-03-20T09:31:45Z",
    "report_id": "aaaaaad35fff30c54c188d99",
    "report_name": "bcc-data-protection-report",
    "report_setting_id": "68483ad35fff30c54c1aaaaa",
    "report_setting_name": "backup-task-report-setting",
    "report_template": "TEAMPLATE.TASK",
    "report_template_id": "string"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
