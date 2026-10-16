# ExportTopSqlTemplatesDetails

TopSQL开关打开后，导出TopSQL模板列表。该功能仅支持付费实例。查询时间间隔最长一小时。

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/top-sql-templates`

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
  --asc
    optional    boolean    query    排序顺序（true:正序, false:逆序）。
  --limit
    optional    integer    query    每页记录数，默认为20，最大取值100。
  --node_id
    optional    string    query    节点ID。
  --offset
    optional    integer    query    偏移量。从第一条数据偏移offset条数据后开始查询，默认为0（偏移0条数据，表示从第一条数据开始查询），必须为数字，不能为负数。
  --sort
    optional    string    query    排序字段（executeNum:执行次数, totalCost:总耗时, avgCost:平均耗时, totalScan: 总扫描行数, avgScan:平均扫描行数）。
```

## 请求示例

1. 执行 `hcloud DAS ExportTopSqlTemplatesDetails --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DAS ExportTopSqlTemplatesDetails --skeleton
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
    "datastore_type": "value",
    "end_at": 1,
    "limit": 1,
    "node_id": "value",
    "offset": 1,
    "sort": "value",
    "start_at": 1
  }
}
```

```bash
hcloud DAS ExportTopSqlTemplatesDetails --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  top_sql_templates.[N].sql_template
    string    SQL模板。
  top_sql_templates.[N].sql_sample_string
    string    SQL样本。
  top_sql_templates.[N].sql_type
    string    SQL操作类型。
  top_sql_templates.[N].db_name
    string    数据库名称。
  top_sql_templates.[N].execute_num
    integer    总执行次数。
  top_sql_templates.[N].total_cost
    number    总耗时(ms)。
  top_sql_templates.[N].avg_cost
    number    平均耗时(ms)。
  top_sql_templates.[N].avg_rows_sent
    number    平均返回行数。
  top_sql_templates.[N].avg_rows_affected
    number    平均影响行数。
  top_sql_templates.[N].avg_lock_time
    number    平均锁等待耗时(ms)。
  top_sql_templates.[N].total_rows_examined
    number    总扫描行数。
  top_sql_templates.[N].avg_rows_examined
    number    平均扫描行数。
  top_sql_templates.[N].total_cost_ratio
    string    总耗时占比。
  top_sql_templates.[N].total_examined_ratio
    string    扫描行数占比。
  top_sql_templates.[N].execute_num_ratio
    string    执行次数占比。
  total_count
    integer    SQL模板总数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "top_sql_templates": [
    {
      "avg_cost": 5000.266666666666,
      "avg_lock_time": 0,
      "avg_rows_affected": 0,
      "avg_rows_examined": 0,
      "avg_rows_sent": 1,
      "db_name": "db_01",
      "execute_num": 30,
      "execute_num_ratio": "23.81%",
      "sql_sample_string": "select sleep(5)",
      "sql_template": "SELECT sleep(?)",
      "sql_type": "select",
      "total_cost": 150008,
      "total_cost_ratio": "100.00%",
      "total_examined_ratio": "-",
      "total_rows_examined": 0
    }
  ],
  "total_count": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
