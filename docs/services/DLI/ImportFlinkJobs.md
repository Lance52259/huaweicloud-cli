# ImportFlinkJobs

通过POST方式，导入flink作业，请求体为JSON格式。

- 云服务：DLI（DLI）
- 接口版本：v1
- 请求方式：`POST /v1.0/{{project_id}}/streaming/jobs/import`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --zip_file
    required    string    body    OBS上导入作业zip文件路径，支持填写目录，导入目录下所有zip文件。
  --is_cover
    optional    boolean    body    若导入作业中存在与服务已有作业同名情况，是否将服务中已有作业覆盖。
```

## 请求示例

```bash
hcloud DLI ImportFlinkJobs --cli-profile=profileName --project_id=value --zip_file=value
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
  "jobs_mapping": [
    {
      "new_job_id": "200",
      "old_job_id": "100",
      "remark": "Job successfully created"
    }
  ],
  "message": "导入作业成功"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DLI.29002",
  "error_msg": "zip file path error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
