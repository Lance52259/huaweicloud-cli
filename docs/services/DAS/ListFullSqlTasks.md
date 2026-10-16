# ListFullSqlTasks

全量SQL开关打开后，查询SQL洞察任务列表。该功能仅支持付费实例。

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/full-sql-tasks`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    请求语言类型。
  --instance_id
    required    string    path    实例ID。
  --asc
    optional    boolean    query    排序顺序（true:正序, false:逆序）。
  --create_at_left
    optional    integer    query    最小任务创建时间（Unix timestamp），单位：毫秒。
  --create_at_right
    optional    integer    query    最大任务创建时间（Unix timestamp），单位：毫秒。
  --db_name
    optional    string    query    数据库名。
  --keyword
    optional    string    query    关键字。
  --limit
    optional    integer    query    每页记录数。最大为100。
  --operation
    optional    string    query    操作类型。
  --page
    optional    integer    query    页码。
  --range_left
    optional    integer    query    最小任务起止时间（Unix timestamp），单位：毫秒。
  --range_right
    optional    integer    query    最大任务起止时间（Unix timestamp），单位：毫秒。
  --sort_field
    optional    string    query    排序字段（create_at:任务创建时间, range_start_at,range_end_at:任务起止时间）。
  --sql_template_id
    optional    string    query    SQL模板ID。
  --status
    optional    string    query    执行状态（0:成功，1:失败）。
  --thread_id
    optional    string    query    线程ID。
  --trx_id
    optional    string    query    事务ID。
  --user
    optional    string    query    用户名。
```

## 请求示例

1. 执行 `hcloud DAS ListFullSqlTasks --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DAS ListFullSqlTasks --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "asc": true,
    "create_at_left": 1,
    "create_at_right": 1,
    "db_name": "value",
    "keyword": "value",
    "limit": 1,
    "operation": "value",
    "page": 1,
    "range_left": 1,
    "range_right": 1,
    "sort_field": "value",
    "sql_template_id": "value",
    "status": "value",
    "thread_id": "value",
    "trx_id": "value",
    "user": "value"
  }
}
```

```bash
hcloud DAS ListFullSqlTasks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  tasks.[N].id
    integer    任务ID。
  tasks.[N].instance_id
    string    实例ID。
  tasks.[N].instance_name
    string    实例名称。
  tasks.[N].node_id
    string    节点ID。
  tasks.[N].start_at
    integer    开始时间（Unix timestamp），单位：毫秒。
  tasks.[N].end_at
    integer    结束时间（Unix timestamp），单位：毫秒。
  tasks.[N].batch_id
    string    批次ID。
  tasks.[N].user_list.[N]
    array<string>    用户名。
  tasks.[N].keyword.[N]
    array<string>    关键字。
  tasks.[N].db_list.[N]
    array<string>    数据库。
  tasks.[N].operation_list.[N]
    array<string>    操作类型。
  tasks.[N].thread_id_list.[N]
    array<string>    线程ID。
  tasks.[N].trx_id_list.[N]
    array<string>    事务ID。
  tasks.[N].status_list.[N]
    array<string>    执行状态（0:成功，1:失败）。
  tasks.[N].sql_template_ids.[N]
    array<string>    SQL模板ID。
  tasks.[N].status
    integer    任务状态（0:等待解析，1:解析中，2:解析完成，-1:失败）。
  tasks.[N].progress
    number    任务进度，取值为0-100。
  tasks.[N].reason
    string    失败原因。
  tasks.[N].create_at
    integer    创建时间（Unix timestamp），单位：毫秒。
  tasks.[N].update_at
    integer    更新时间（Unix timestamp），单位：毫秒。
  total
    integer    总数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "tasks": [
    {
      "create_at": 1738740285113,
      "end_at": 1738720800000,
      "id": 1128,
      "instance_id": "da304cd5bbb944de828759bc7be3d3fein01",
      "progress": 100,
      "start_at": 1738717200000,
      "status": 2,
      "update_at": 1738740294826
    }
  ],
  "total": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
