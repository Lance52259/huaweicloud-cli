# ShowUserReviewAttachmentUploadingAddress

用户获取附件上传url

- 云服务：MetaStudio（MetaStudio）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/voice-training-manage/user/jobs/{{job_id}}/review-attachment-uploading-address-url`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --job_id
    required    string    path    任务id
  --end_number
    optional    integer    query    结束序号
  --start_number
    optional    integer    query    起始序号
```

## 请求示例

```bash
hcloud MetaStudio ShowUserReviewAttachmentUploadingAddress --cli-profile=profileName --project_id=value --job_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  addresses.[N].number
    integer    序号
  addresses.[N].uploading_url
    string    上传url
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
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
