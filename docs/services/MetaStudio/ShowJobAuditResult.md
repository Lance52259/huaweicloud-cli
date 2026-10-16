# ShowJobAuditResult

获取语音训练任务审核结果。

- 云服务：MetaStudio（MetaStudio）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/voice-training-manage/user/jobs/{{job_id}}/audit-result`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --job_id
    required    string    path    任务id。
```

## 请求示例

```bash
hcloud MetaStudio ShowJobAuditResult --cli-profile=profileName --project_id=value --job_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  system_audit_result.audit_time
    integer    操作时间。
  system_audit_result.errors.[N].audio_name
    string    音频文件名。
  system_audit_result.errors.[N].text_name
    string    文本文件名。
  system_audit_result.errors.[N].error_code
    string    异常错误码。
  system_audit_result.errors.[N].error_message
    string    异常错误信息。
  admin_audit_result.message
    string    审核信息。
  admin_audit_result.attachment_name
    string    附件名称。
  admin_audit_result.attachment_url
    string    附件下载地址。
  admin_audit_result.audit_time
    integer    操作时间。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "admin_audit_result": {
    "attachment_name": "attachment_file_name",
    "attachment_url": "https://attachment_download_url",
    "audit_time": 123,
    "message": "message"
  },
  "system_audit_result": {
    "audit_time": 123,
    "errors": [
      {
        "audio_name": "audio_0.wav",
        "error_code": "MSS.12345678",
        "error_message": "error description",
        "text_name": "text_0.txt"
      }
    ]
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
