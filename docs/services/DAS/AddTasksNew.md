# AddTasksNew

创建全量SQL明细解析任务

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/fullsql/task/add-tasks`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud DAS AddTasksNew --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DAS AddTasksNew --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "db_list": "test_db",
    "end_at": 1641081599000,
    "instance_id": "12345",
    "keyword": "SELECT",
    "node_id": "node-123",
    "operation_list": "SELECT",
    "sql_template_ids": "12345",
    "start_at": 1640995200000,
    "status_list": "success",
    "thread_id_list": "123",
    "trx_id_list": "456",
    "user_list": "root"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DAS AddTasksNew --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
