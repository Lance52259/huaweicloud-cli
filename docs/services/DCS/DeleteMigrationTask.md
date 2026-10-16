# DeleteMigrationTask

删除数据迁移任务。

- 云服务：DCS（DCS）
- 接口版本：v2
- 请求方式：`DELETE /v2/{{project_id}}/migration-tasks/delete`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --task_id_list.[N]
    required    array<string>    body    删除的迁移任务ID列表。
```

## 请求示例

1. 执行 `hcloud DCS DeleteMigrationTask --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DCS DeleteMigrationTask --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "task_id_list": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DCS DeleteMigrationTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  task_id_list.[N]
    array<string>    删除的迁移任务ID列表。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "task_id_list": [
    "2fb6b7e2-5eb8-4380-9d60-ce8d12b19aca"
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
