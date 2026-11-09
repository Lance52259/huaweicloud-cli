# BatchAddFullSqlTasks

批量创建全量SQL明细解析任务

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/fullsql/task/batch-add`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --query_reqs.[N].end_at
    required    integer    body    结束时间（Unix timestamp），单位：毫秒
  --query_reqs.[N].instance_id
    required    string    body    实例ID，实例的唯一标识
  --query_reqs.[N].start_at
    required    integer    body    开始时间（Unix timestamp），单位：毫秒
  --query_reqs.[N].db_list
    optional    string    body    数据库，可组合，用逗号分隔
  --query_reqs.[N].keyword
    optional    string    body    关键字，可组合，用逗号分隔
  --query_reqs.[N].node_id
    optional    string    body    节点ID，实例节点的唯一标识
  --query_reqs.[N].operation_list
    optional    string    body    操作类型，可组合，用逗号分隔
  --query_reqs.[N].sql_template_ids
    optional    string    body    SQL模板ID，可组合，用逗号分隔
  --query_reqs.[N].status_list
    optional    string    body    执行状态，可组合，用逗号分隔
  --query_reqs.[N].thread_id_list
    optional    string    body    线程ID，可组合，用逗号分隔
  --query_reqs.[N].trx_id_list
    optional    string    body    事务ID，可组合，用逗号分隔
  --query_reqs.[N].user_list
    optional    string    body    用户名，可组合，用逗号分隔
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DAS BatchAddFullSqlTasks --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DAS BatchAddFullSqlTasks --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "query_reqs": [
      {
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
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DAS BatchAddFullSqlTasks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  ids.[N]
    array<integer>    任务ID列表
  total
    integer    总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
