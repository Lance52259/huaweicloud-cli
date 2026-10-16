# ExportSlowSqlStatistics

慢SQL开关打开后，导出慢SQL统计数据。

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/instances/{{instance_id}}/slow-sql-statistics`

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
    required    string    body    数据库类型。慢SQL统计支持的类型：DDS-Community。
  --end_at
    required    integer    body    结束时间（Unix timestamp），单位：毫秒。
  --start_at
    required    integer    body    开始时间（Unix timestamp），单位：毫秒。
  --limit
    optional    integer    body    每页记录数，默认为20，最大取值100。
  --node_ids.[N]
    optional    array<string>    body    节点ID列表。
  --offset
    optional    integer    body    偏移量。从第一条数据偏移offset条数据后开始查询，默认为0（偏移0条数据，表示从第一条数据开始查询），必须为数字，不能为负数。
  --statistics_field
    optional    string    body    统计字段。支持统计的字段：node_id、sql_type、db_name、collection、user、client。默认使用node_id统计。
```

## 请求示例

1. 执行 `hcloud DAS ExportSlowSqlStatistics --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DAS ExportSlowSqlStatistics --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "datastore_type": "value",
    "end_at": 1,
    "limit": 1,
    "node_ids": [
      {}
    ],
    "offset": 1,
    "start_at": 1,
    "statistics_field": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DAS ExportSlowSqlStatistics --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  statistics_list.[N].execute_count
    integer    执行次数。
  statistics_list.[N].avg_execute_time
    number    平均执行耗时(s)。
  statistics_list.[N].max_execute_time
    number    最大执行耗时(s)。
  statistics_list.[N].avg_lock_wait_time
    number    平均锁等待时间(s)。
  statistics_list.[N].max_lock_wait_time
    number    最大锁等待时间(s)。
  statistics_list.[N].avg_rows_sent
    number    平均返回文档数。
  statistics_list.[N].max_rows_sent
    number    最大返回文档数。
  statistics_list.[N].avg_rows_examined
    number    平均扫描文档数。
  statistics_list.[N].max_rows_examined
    number    最大扫描文档数。
  statistics_list.[N].avg_key_examined
    number    平均扫描索引数。
  statistics_list.[N].max_key_examined
    number    最大扫描索引数。
  statistics_list.[N].node_id
    string    节点ID，按node_id统计时赋值。
  statistics_list.[N].node_name
    string    节点名称，按node_id统计时赋值。
  statistics_list.[N].sql_type
    string    语句类型，按sql_type统计时赋值。
  statistics_list.[N].db_name
    string    库名，按db_name、collection统计时赋值。
  statistics_list.[N].collection
    string    数据库表，按collection统计时赋值。
  statistics_list.[N].user
    string    用户名，按user统计时赋值。
  statistics_list.[N].client
    string    客户端，按client统计时赋值。
  total_count
    integer    总数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "statistics_list": [
    {
      "avg_execute_time": 5.000509315066868,
      "avg_key_examined": 0,
      "avg_lock_wait_time": 1,
      "avg_rows_examined": 0,
      "avg_rows_sent": 1,
      "execute_count": 6,
      "max_execute_time": 5.008123874664307,
      "max_key_examined": 0,
      "max_lock_wait_time": 1,
      "max_rows_examined": 0,
      "max_rows_sent": 1,
      "node_id": "fec05693c76c4f389561051db430324cno02",
      "node_name": "dds-1234_node_1"
    }
  ],
  "total_count": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
