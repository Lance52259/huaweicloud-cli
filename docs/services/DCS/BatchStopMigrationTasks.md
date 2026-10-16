# BatchStopMigrationTasks

批量停止数据迁移任务，接口响应成功，仅表示下发任务成功。查询到迁移任务状态为TERMINATED时，即停止成功。

- 云服务：DCS（DCS）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/migration-task/batch-stop`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --migration_tasks.[N]
    required    array<string>    body    数据迁移任务ID。
```

## 请求示例

1. 执行 `hcloud DCS BatchStopMigrationTasks --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DCS BatchStopMigrationTasks --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "migration_tasks": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DCS BatchStopMigrationTasks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  migration_tasks.[N].result
    string    下发停止迁移任务操作结果。
  migration_tasks.[N].task_id
    string    数据迁移任务ID。
  migration_tasks.[N].error_msg
    string    错误信息
  migration_tasks.[N].error_code
    string    错误码
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "migration_tasks": [
    {
      "result": "success",
      "task_id": "b21989ec-2889-4b8e-99db-19c073425ec2"
    },
    {
      "result": "failed",
      "task_id": "5130d57f-640a-435b-bc3a-0fb1860a5340"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DCS.4855",
  "error_msg": "invalid migration task id in the request."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
