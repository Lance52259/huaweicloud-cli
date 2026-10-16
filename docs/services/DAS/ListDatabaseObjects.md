# ListDatabaseObjects

查询数据库对象列表

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/connections/{{connection_id}}/get-db-obj-list`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --connection_id
    required    string    path    连接ID
  --end_at
    required    integer    query    结束时间(Unix timestamp),单位:毫秒
  --page_num
    required    integer    query    页码
  --page_size
    required    integer    query    每页记录数
  --start_at
    required    integer    query    开始时间(Unix timestamp),单位:毫秒
  --cur_page
    optional    string    query    -
  --db_id
    optional    string    query    数据库ID
  --db_name
    optional    string    query    数据库名称
  --extra_order
    optional    string    query    额外排序方式
  --extra_order_by
    optional    string    query    额外排序字段
  --is_sys
    optional    string    query    是否系统对象
  --keywords
    optional    string    query    -
  --node_id
    optional    string    query    节点ID
  --node_type
    optional    string    query    节点类型
  --obj_name
    optional    string    query    -
  --obj_sub_type
    optional    string    query    对象子类型
  --obj_type
    optional    string    query    对象类型
  --order
    optional    string    query    排序方式（asc/desc）
  --order_by
    optional    string    query    排序字段
  --per_page
    optional    string    query    -
  --ret_type
    optional    string    query    返回类型
  --schema_name
    optional    string    query    Schema名称
  --table_id
    optional    string    query    表ID
  --table_name
    optional    string    query    表名
```

## 请求示例

1. 执行 `hcloud DAS ListDatabaseObjects --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DAS ListDatabaseObjects --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "connection_id": "value",
    "project_id": "value"
  },
  "query": {
    "cur_page": "value",
    "db_id": "value",
    "db_name": "value",
    "end_at": 1,
    "extra_order": "value",
    "extra_order_by": "value",
    "is_sys": "value",
    "keywords": "value",
    "node_id": "value",
    "node_type": "value",
    "obj_name": "value",
    "obj_sub_type": "value",
    "obj_type": "value",
    "order": "value",
    "order_by": "value",
    "page_num": 1,
    "page_size": 1,
    "per_page": "value",
    "ret_type": "value",
    "schema_name": "value",
    "start_at": 1,
    "table_id": "value",
    "table_name": "value"
  }
}
```

```bash
hcloud DAS ListDatabaseObjects --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data
    object    数据库对象信息列表
  total
    integer    列表大小
  object_type
    string    对象类型
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
