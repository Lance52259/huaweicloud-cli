# CopyJob

DRS支持通过克隆功能，快速复制现有同步任务的配置。

- 云服务：DRS（DRS）
- 接口版本：v5
- 请求方式：`POST /v5/{{project_id}}/jobs/clone`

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
    required    string    body    被克隆任务ID。
  --name
    required    string    body    克隆任务名称。名称在4位到50位之间，必须以字母开头，可以包含字母、数字、中划线或下划线，不能包含其他特殊字符，任务名称不能重复。
  --task_version
    optional    string    body    任务版本号，新UX任务为2.0。默认为空，即克隆老任务。
```

## 请求示例

1. 执行 `hcloud DRS CopyJob/v5 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DRS CopyJob/v5 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "job_id": "value",
    "name": "value",
    "task_version": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DRS CopyJob/v5 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 202）字段：

```text
  id
    string    任务ID。
  name
    string    任务名称。
  status
    string    任务状态。
  create_time
    string    任务创建时间。
  is_clone_job
    string    是否为克隆任务。
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "create_time": "2022-11-07T16:15:18Z",
  "id": "c7debc9c-8e09-4a5d-8dd6-cc44f78jb20r",
  "is_clone_job": true,
  "name": "DRS-1234",
  "status": "CREATING"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DRS.10000001",
  "error_msg": "Failed."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
