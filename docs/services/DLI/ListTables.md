# ListTables

该API用于查询指定数据库下符合过滤条件的或所有的表信息。

- 云服务：DLI（DLI）
- 接口版本：v1
- 请求方式：`GET /v1.0/{{project_id}}/databases/{{database_name}}/tables`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --database_name
    required    string    path    查看表所在的数据库名称。
  --current-page
    optional    integer    query    -
  --keyword
    optional    string    query    过滤表名称的关键词。
  --page-size
    optional    integer    query    -
  --table-type
    optional    string    query    -
  --with-detail
    optional    boolean    query    是否获取表的详细信息（所有者，size等）。
  --with-priv
    optional    boolean    query    -
```

## 请求示例

1. 执行 `hcloud DLI ListTables --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DLI ListTables --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "database_name": "value",
    "project_id": "value"
  },
  "query": {
    "current-page": 1,
    "keyword": "value",
    "page-size": 1,
    "table-type": "value",
    "with-detail": true,
    "with-priv": true
  }
}
```

```bash
hcloud DLI ListTables --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  is_success
    boolean    执行请求是否成功。“true”表示请求执行成功。
  message
    string    系统提示信息，执行成功时，信息可能为空。
  table_count
    integer    表的总个数。
  tables
    array    表的信息。
  tables.create_time
    integer    表创建时间。是单位为“毫秒”的时间戳。
  tables.current-page
    integer    当前页码，最小为1。
  tables.data_location
    string    数据存储位置，分为MANAGED，EXTERNAL和VIEW，其中EXTERNAL包括OBS表、CLoudTable表。
  tables.data_type
    string    所列OBS表数据的类型，目前支持：parquet、ORC、CSV、JSON、Carbon、Avro格式。只有OBS表有该参数，其他表没有该参数。
  tables.last_access_time
    integer    最近更新时间。是单位为“毫秒”的时间戳。
  tables.location
    string    OBS表上的存储路径。
  tables.owner
    string    表创建者。
  tables.page-size
    integer    分页大小，最小为1，最大为100。
  tables.partition_columns
    array    分区字段。只有OBS分区表有该参数，其他表没有该参数。
  tables.table_name
    string    表名称。
  tables.table_size
    integer    DLI表的大小。非DLI表该参数值为0。
  tables.table_type
    string    表类型：
    OBS表为EXTERNAL
    DLI表为MANAGED
    View为VIEW
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "is_success": true,
  "message": "message",
  "table_count": 1,
  "tables": [
    {
      "create_time": 0,
      "current-page": 0,
      "data_location": "OBS",
      "data_type": "csv",
      "last_access_time": 0,
      "location": "s3a://DLI/sqldata/data.txt",
      "owner": "test",
      "page-size": 1,
      "partition_columns": "[\"a0\"]",
      "table_name": "obs_t",
      "table_size": 0,
      "table_type": "EXTERNAL"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
