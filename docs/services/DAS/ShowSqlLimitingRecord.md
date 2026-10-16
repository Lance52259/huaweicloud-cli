# ShowSqlLimitingRecord

获取SQL限流记录

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/sql-limiting/get-sql-limiting-record`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID
  --engine_type
    required    string    query    数据库引擎类型
  --cur_page
    optional    string    query    页码
  --db_name
    optional    string    query    数据库名称
  --node_id
    optional    string    query    节点ID
  --per_page
    optional    string    query    每页记录数
  --query_id
    optional    string    query    查询ID
  --sql_type
    optional    string    query    SQL类型
```

## 请求示例

1. 执行 `hcloud DAS ShowSqlLimitingRecord --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DAS ShowSqlLimitingRecord --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "cur_page": "value",
    "db_name": "value",
    "engine_type": "value",
    "node_id": "value",
    "per_page": "value",
    "query_id": "value",
    "sql_type": "value"
  }
}
```

```bash
hcloud DAS ShowSqlLimitingRecord --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  sql_limiting_record_list.[N].item_id
    string    SQL限流规则ID
  sql_limiting_record_list.[N].type
    string    SQL类型
  sql_limiting_record_list.[N].key_str
    string    限流规则
  sql_limiting_record_list.[N].max_connection
    string    最大并发数
  sql_limiting_record_list.[N].max_waiting
    string    最大等待时间
  sql_limiting_record_list.[N].cur_connection
    integer    当前并发数
  sql_limiting_record_list.[N].cur_reject
    integer    当前拦截数
  sql_limiting_record_list.[N].total_reject
    integer    总拦截数
  sql_limiting_record_list.[N].create_at
    string    创建时间
  sql_limiting_record_list.[N].query_id
    string    PostgreSQL限流语句标准化后唯一标识
  total
    integer    SQL限流规则总数
  can_show_limit_count
    boolean    实例是否支持展示显示限流触发次数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
