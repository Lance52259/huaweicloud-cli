# BatchDeleteRocketMqMigrationTask

批量删除元数据迁移任务。

- 云服务：RocketMQ（RocketMQ）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/instances/{{instance_id}}/metadata/batch-delete`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    **参数解释**：
    实例ID。获取方法如下：调用“查询所有实例列表”接口，从响应体中获取实例ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --task_ids.[N]
    required    array<string>    body    **参数解释**：
    需要删除的任务列表。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及。
```

## 请求示例

1. 执行 `hcloud RocketMQ BatchDeleteRocketMqMigrationTask --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RocketMQ BatchDeleteRocketMqMigrationTask --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "task_ids": [
      {}
    ]
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud RocketMQ BatchDeleteRocketMqMigrationTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  success_task_list.[N]
    array<string>    **参数解释**：
    删除成功的任务列表。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "success_task_list": [
    "1b8f2c93-8057-4bdd-9be5-5b6883737099",
    "fa89699b-61b9-497d-b1ac-972623f3c0ce"
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
