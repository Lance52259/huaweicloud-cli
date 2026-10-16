# RestartCompareJobs

继续对比任务

- 云服务：DRS（DRS）
- 接口版本：v5
- 请求方式：`POST /v5/{{project_id}}/jobs/{{job_id}}/compare/restart`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    请求语言类型。
  --job_id
    required    string    path    任务ID。
  --compare_job_ids.[N]
    required    array<string>    body    操作的对比任务ID列表。
```

## 请求示例

1. 执行 `hcloud DRS RestartCompareJobs/v5 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DRS RestartCompareJobs/v5 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "compare_job_ids": [
      {}
    ]
  },
  "path": {
    "job_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DRS RestartCompareJobs/v5 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 202）字段：

```text
  request_id
    string    请求ID
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "request_id": "8c283eb4-65a9-4c6e-96fc-f268b0e3c443"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DRS.M10018",
  "error_msg": "Current version does not support pause or restart compare job."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
