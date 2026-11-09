# ShowExecutionPlan

获取执行计划

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/connections/{{connection_id}}/get-plan`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --connection_id
    required    string    path    连接ID
  --curpage
    required    integer    body    页码，取值范围：[0, 2^31-1]
  --database_name
    required    string    body    数据库名称
  --perpage
    required    integer    body    每页记录数，取值范围：[0, 100]
  --sql_script
    required    string    body    SQL脚本
  --ignore_limit
    optional    boolean    body    是否忽略限制
  --node_id
    optional    string    body    实例节点ID，实例节点的唯一标识
  --node_type
    optional    string    body    节点类型（master：主节点，slave：副节点，readreplica：只读节点）
  --schema_name
    optional    string    body    schema名称
  --use_default_search_path
    optional    boolean    body    PostgreSQL是否使用默认searchPath（仅在实例是PostgreSQL时可用）
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DAS ShowExecutionPlan --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DAS ShowExecutionPlan --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "curpage": 1,
    "database_name": "test_db",
    "ignore_limit": false,
    "node_id": "node-123",
    "node_type": "master",
    "perpage": 10,
    "schema_name": "public",
    "sql_script": "SELECT * FROM users",
    "use_default_search_path": true
  },
  "path": {
    "connection_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DAS ShowExecutionPlan --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  column_values.[N]
    array<object>    字段值
  metadata.[N].auto_increment
    boolean    是否自增
  metadata.[N].data_type
    string    数据类型
  metadata.[N].db_name
    string    数据库名称
  metadata.[N].label
    string    标签
  metadata.[N].name
    string    名称
  metadata.[N].real_name
    string    实际名称
  metadata.[N].size
    integer    尺寸大小
  metadata.[N].table_name
    string    表名
  metadata.[N].schema_name
    string    schema名称
  metadata.[N].readonly
    boolean    是否只读
  metadata.[N].is_binary
    boolean    是否二进制
  metadata.[N].int_data_type
    integer    数据类型
  result_type
    string    结果集类型
  rows
    integer    行数
  time_delay
    integer    执行耗时
  can_edit
    boolean    结果集是否可编辑
  can_export
    boolean    结果集是否可导出
  edit_db_name
    string    编辑库名
  edit_table
    string    编辑表名
  edit_primary_keys.[N]
    array<string>    主键信息
  cannot_edit_reason
    integer    不能编辑的原因
  extend_datas.[N]
    array<object>    额外信息
  data_sum
    integer    数据总量
  big_table
    boolean    是否为大表
  warning.[N]
    array<string>    执行命令告警信息
  sql
    string    要执行的SQL语句
  explain_sql
    boolean    是否为执行计划语句
  page_state
    string    页面状态
  exceed_data
    boolean    查询结果是否超过规定大小
  execute_status
    string    执行状态（finished：执行完毕，pending：执行中）
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
