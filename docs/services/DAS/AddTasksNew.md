# AddTasksNew

创建全量SQL明细解析任务

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/fullsql/task/add-tasks`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --end_at
    required    integer    body    结束时间（Unix timestamp），单位：毫秒
  --instance_id
    required    string    body    实例ID，实例的唯一标识
  --start_at
    required    integer    body    开始时间（Unix timestamp），单位：毫秒
  --db_list
    optional    string    body    数据库，可组合，用逗号分隔
  --keyword
    optional    string    body    关键字，可组合，用逗号分隔
  --node_id
    optional    string    body    节点ID，实例节点的唯一标识
  --operation_list
    optional    string    body    操作类型，可组合，用逗号分隔
  --sql_template_ids
    optional    string    body    SQL模板ID，可组合，用逗号分隔
  --status_list
    optional    string    body    执行状态，可组合，用逗号分隔
  --thread_id_list
    optional    string    body    线程ID，可组合，用逗号分隔
  --trx_id_list
    optional    string    body    事务ID，可组合，用逗号分隔
  --user_list
    optional    string    body    用户名，可组合，用逗号分隔
```

## 请求示例

1. 执行 `hcloud DAS AddTasksNew --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DAS AddTasksNew --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "db_list": "value",
    "end_at": 1,
    "instance_id": "value",
    "keyword": "value",
    "node_id": "value",
    "operation_list": "value",
    "sql_template_ids": "value",
    "start_at": 1,
    "status_list": "value",
    "thread_id_list": "value",
    "trx_id_list": "value",
    "user_list": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DAS AddTasksNew --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
