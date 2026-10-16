# ExportSlowSqlTemplatesDetails

慢SQL开关打开后，导出慢SQL模板列表。免费实例仅支持查看最近一小时数据。查询时间间隔最长一天。

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/slow-sql-templates`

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
  --datastore_type
    required    string    query    数据库类型。支持MySQL和GaussDB(for MySQL)。
  --end_at
    required    integer    query    结束时间（Unix timestamp），单位：毫秒。
  --start_at
    required    integer    query    开始时间（Unix timestamp），单位：毫秒。
  --db_name
    optional    string    query    数据库名称。
  --limit
    optional    integer    query    每页记录数，默认为20，最大取值100。
  --offset
    optional    integer    query    偏移量。从第一条数据偏移offset条数据后开始查询，默认为0（偏移0条数据，表示从第一条数据开始查询），必须为数字，不能为负数。
```

## 请求示例

1. 执行 `hcloud DAS ExportSlowSqlTemplatesDetails --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DAS ExportSlowSqlTemplatesDetails --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "datastore_type": "value",
    "db_name": "value",
    "end_at": 1,
    "limit": 1,
    "offset": 1,
    "start_at": 1
  }
}
```

```bash
hcloud DAS ExportSlowSqlTemplatesDetails --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  slow_sql_templates.[N].sql_template
    string    SQL模板。
  slow_sql_templates.[N].sql_template_id
    string    SQL模板ID。
  slow_sql_templates.[N].sql_sample
    string    SQL样本。
  slow_sql_templates.[N].sql_sample_user
    string    SQL样本执行用户。
  slow_sql_templates.[N].db_names.[N]
    array<string>    库名。
  slow_sql_templates.[N].execute_count
    integer    执行次数。
  slow_sql_templates.[N].avg_execute_time
    number    平均执行耗时(ms)。
  slow_sql_templates.[N].max_execute_time
    number    最大执行耗时(ms)。
  slow_sql_templates.[N].avg_lock_wait_time
    number    平均锁等待时间(ms)。
  slow_sql_templates.[N].max_lock_wait_time
    number    最大锁等待时间(ms)。
  slow_sql_templates.[N].avg_rows_examined
    number    平均扫描行数。
  slow_sql_templates.[N].max_rows_examined
    number    最大扫描行数。
  slow_sql_templates.[N].avg_rows_sent
    number    平均返回行数。
  slow_sql_templates.[N].max_rows_sent
    number    最大返回行数。
  total_count
    integer    慢日志模板总数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "slow_sql_templates": [
    {
      "avg_execute_time": 5.000509315066868,
      "avg_lock_wait_time": 0,
      "avg_rows_examined": 0,
      "avg_rows_sent": 1,
      "db_names": [
        "db_01"
      ],
      "execute_count": 27,
      "max_execute_time": 5.008123874664307,
      "max_lock_wait_time": 0,
      "max_rows_examined": 0,
      "max_rows_sent": 1,
      "sql_sample": "select sleep(5);\\n",
      "sql_sample_user": "root[root]",
      "sql_template": "SELECT sleep(?);",
      "sql_template_id": "1D7880577913B207"
    }
  ],
  "total_count": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
