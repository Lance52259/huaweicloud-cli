# ShowSqlJobProgress

该API用于获取作业执行进度信息，如果作业正在执行，可以获取到子作业的信息，如果作业刚开始或者已经结束，不可以获取到子作业信息。

- 云服务：DLI（DLI）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/jobs/{{job_id}}/progress`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --job_id
    required    string    path    作业ID
```

## 请求示例

```bash
hcloud DLI ShowSqlJobProgress --cli-profile=profileName --project_id=value --job_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "is_success": true,
  "job_id": "85798b38-ae44-48eb-bb90-7cf0dcdafe7b",
  "message": "",
  "progress": 0,
  "status": "RUNNING",
  "sub_job_id": 0,
  "sub_jobs": [
    {
      "id": 0,
      "job_group": "85798b38-ae44-48eb-bb90-7cf0dcdafe7b",
      "name": "runJob at FileFormatWriter.scala:266",
      "num_active_stages": 1,
      "num_active_tasks": 1,
      "num_completed_indices": 0,
      "num_completed_stages": 0,
      "num_completed_tasks": 0,
      "num_failed_stages": 0,
      "num_failed_tasks": 0,
      "num_killed_tasks": 0,
      "num_skipped_stages": 0,
      "num_skipped_tasks": 0,
      "num_tasks": 1,
      "stage_ids": [
        0
      ],
      "status": "RUNNING",
      "submission_time": "Mon Jul 27 17:24:03 CST 2020"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DLI.0999",
  "error_msg": "The queue backend version is too old or the queue is busy."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
