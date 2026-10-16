# BatchDeleteQueuePlans

该API用于批量删除队列定时扩缩容计划。

- 云服务：DLI（DLI）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/queues/{{queue_name}}/plans/batch-delete`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --queue_name
    required    string    path    待删除定时扩缩计划的队列名称
  --plan_ids.[N]
    required    array<integer>    body    表示SQL语句的类型
```

## 请求示例

1. 执行 `hcloud DLI BatchDeleteQueuePlans --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DLI BatchDeleteQueuePlans --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "plan_ids": [
      {}
    ]
  },
  "path": {
    "project_id": "value",
    "queue_name": "value"
  }
}
```

```bash
hcloud DLI BatchDeleteQueuePlans --cli-profile=profileName --cli-jsonInput=request.json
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
  "message": ""
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DLI.0002",
  "error_msg": "The plans with id 8,9 does not exist."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
