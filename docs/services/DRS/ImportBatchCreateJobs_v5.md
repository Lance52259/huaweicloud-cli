# ImportBatchCreateJobs

批量导入任务

- 云服务：DRS（DRS）
- 接口版本：v5
- 请求方式：`POST /v5/{{project_id}}/jobs/template`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    请求语言类型。
  --file
    required    file    formData    待上传的模板文件。
  --type
    optional    string    formData    任务类型，迁移，同步，灾备等。
    - migration
    - sync
    - cloudDataGuard
```

## 请求示例

1. 执行 `hcloud DRS ImportBatchCreateJobs/v5 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DRS ImportBatchCreateJobs/v5 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "formData": {
    "file": "path/to/file",
    "type": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DRS ImportBatchCreateJobs/v5 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  async_job_id
    string    批量导入任务id。
  import_error_messages.[N].sheet_name
    string    sheet名称。
  import_error_messages.[N].row_rum
    string    行号。
  import_error_messages.[N].value
    string    字段值。
  import_error_messages.[N].error_message
    string    错误信息。
  error_code
    string    错误码。
  error_msg
    string    错误描述。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "async_job_id ": "dc6016cf-f3b6-4c2d-b4d7-5084b0fdf456"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DRS.10120001",
  "error_msg": "解析导入文件失败",
  "import_error_messages": [
    {
      "error_message": "base_info.tags parse object failed.",
      "row_rum": "10",
      "sheet_name": "sheet0",
      "value": "test"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
