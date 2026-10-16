# ListTables

查询离线数据表列表。

- 云服务：IoTAnalytics（IoTAnalytics）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/tables`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --keyword
    optional    string    query    过滤表名称的关键词。
  --limit
    optional    integer    query    每页显示的最大作业个数，范围: [1, 100]。默认值：10。
  --offset
    optional    integer    query    当前偏移量，默认为0。
  --order
    optional    string    query    指定作业排序的升降序，默认为desc（降序），支持asc（升序）、desc（降序）两种排序方式。
  --order_by
    optional    string    query    指定作业排序字段，默认为created_time（作业创建时间），支持created_time(作业创建时间)、modified_time（作业更新时间） 、job_name（作业名称）三种排序字段。
  --tag
    optional    string    query    过滤标签的关键字
```

## 请求示例

1. 执行 `hcloud IoTAnalytics ListTables --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IoTAnalytics ListTables --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "keyword": "value",
    "limit": 1,
    "offset": 1,
    "order": "value",
    "order_by": "value",
    "tag": "value"
  }
}
```

```bash
hcloud IoTAnalytics ListTables --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  tables.[N].table_id
    string    表ID。
  tables.[N].table_name
    string    表名称。
  tables.[N].table_alias
    string    表别名。
  tables.[N].created_time
    string    表创建时间。
  tables.[N].modified_time
    string    表更新时间。
  tables.[N].data_location
    string    数据存储位置，分为IoTA和VIEW
  tables.[N].data_type
    string    数据类型，包括“csv”，“parquet”。
  tables.[N].data_source
    string    数据来源。来源类型有：pipeline, default. 默认为default.
  tables.[N].table_type
    string    表类型:IoTA表为MANAGED, View为VIEW
  tables.[N].description
    string    表的描述信息。
  tables.[N].partition_columns.[N]
    array<string>    分区字段。只有OBS分区表有该参数，其他表没有该参数。
  tables.[N].data_store_id
    string    仅当数据来源为pipeline时返回。Data Store ID.
  tables.[N].tags
    string    标签。
  count
    integer    数据表总数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 0,
  "tables": [
    {
      "created_time": "string",
      "data_location": "string",
      "data_source": "string",
      "data_store_id": "string",
      "data_type": "string",
      "description": "string",
      "modified_time": "string",
      "partition_columns": [
        "string"
      ],
      "table_alias": "string",
      "table_id": "string",
      "table_name": "string",
      "table_type": "string",
      "tags": "string"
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
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
