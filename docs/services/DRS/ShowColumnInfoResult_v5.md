# ShowColumnInfoResult

获取指定数据库表列信息

- 云服务：DRS（DRS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/job/{{job_id}}/columns`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    请求语言类型。
  --job_id
    required    string    path    任务ID。
  --query_id
    required    string    query    指定数据库表的列信息采集的ID，提交采集指定数据库表的列信息接口返回的ID。
  --limit
    optional    integer    query    查询返回记录的数量限制。
  --offset
    optional    integer    query    偏移量，表示查询该偏移量后面的记录。
```

## 请求示例

1. 执行 `hcloud DRS ShowColumnInfoResult/v5 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DRS ShowColumnInfoResult/v5 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "job_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "query_id": "value"
  }
}
```

```bash
hcloud DRS ShowColumnInfoResult/v5 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  results.[N].db_name
    string    数据库库名称。
  results.[N].schema_name
    string    数据库schema名称。
  results.[N].table_name
    string    数据库表名称。
  results.[N].column_infos.[N].column_name
    string    列名
  results.[N].column_infos.[N].column_type
    string    列类型
  results.[N].column_infos.[N].primary_key_or_unique_index
    string    主键或者唯一索引
  results.[N].column_infos.[N].column_mapped_name
    string    列映射后的名称
  results.[N].column_infos.[N].is_filtered
    boolean    该列是否过滤
  results.[N].column_infos.[N].is_partition_key
    boolean    该列是否partitionKey
  results.[N].total_count
    integer    数据库列信息总数，与分页无关，仅作为返回体参数
  total_count
    integer    列表中的项目总数，与分页无关
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "results": [
    {
      "column_infos": [
        {
          "column_mapped_name": null,
          "column_name": "id",
          "column_type": "NUMBER",
          "is_filtered": false,
          "is_partition_key": false,
          "primary_key_or_unique_index": "PRI"
        },
        {
          "column_mapped_name": null,
          "column_name": "C1",
          "column_type": "VARCHAR2",
          "is_filtered": false,
          "is_partition_key": false,
          "primary_key_or_unique_index": ""
        },
        {
          "column_mapped_name": null,
          "column_name": "C2",
          "column_type": "VARCHAR2",
          "is_filtered": false,
          "is_partition_key": false,
          "primary_key_or_unique_index": ""
        }
      ],
      "db_name": "testdb02",
      "table_name": "test5",
      "total_count": 3
    }
  ],
  "total_count": 1
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DRS.10000010",
  "error_msg": "Job does not exist, please check job ID."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
