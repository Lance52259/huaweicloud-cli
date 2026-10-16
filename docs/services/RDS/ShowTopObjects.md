# ShowTopObjects

查询top对象

- 云服务：RDS（RDS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/ops/top/objects`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言
  --instance_id
    required    string    path    实例ID。
  --database_name
    optional    string    query    数据库名
  --limit
    optional    integer    query    查询记录数。默认为1000，不能为负数，最小值为1，最大值为1000。
  --offset
    optional    integer    query    索引位置，偏移量。从第一条数据偏移offset条数据后开始查询，默认为0（偏移0条数据，表示从第一条数据开始查询），必须为数字，不能为负数。
  --order
    optional    string    query    排序规则
  --top
    optional    integer    query    top行数
```

## 请求示例

1. 执行 `hcloud RDS ShowTopObjects --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RDS ShowTopObjects --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "database_name": "value",
    "limit": 1,
    "offset": 1,
    "order": "value",
    "top": 1
  }
}
```

```bash
hcloud RDS ShowTopObjects --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  cur_time
    integer    更新时间
  top_object_list
    array    明细
  top_object_list.avg_elapsed_time
    string    平均执行耗时
  top_object_list.avg_logical_io
    string    平均逻辑io
  top_object_list.avg_logical_reads
    string    平均逻辑读
  top_object_list.avg_logical_writes
    string    平均逻辑写
  top_object_list.avg_physical_reads
    string    平均物理读
  top_object_list.avg_rows
    string    平均返回行
  top_object_list.avg_worker_time
    string    平均cpu耗时(单位为毫秒)
  top_object_list.database_name
    string    数据库名
  top_object_list.execution_count
    string    执行次数
  top_object_list.last_elapsed_time
    string    最近执行耗时
  top_object_list.last_execution_time
    string    最近执行时间
  top_object_list.last_logical_io
    string    最近逻辑io
  top_object_list.last_logical_reads
    string    最近逻辑读
  top_object_list.last_logical_writes
    string    最近逻辑写
  top_object_list.last_physical_reads
    string    最近物理读
  top_object_list.last_rows
    string    最近返回行
  top_object_list.last_worker_time
    string    最近cpu耗时(单位为毫秒)
  top_object_list.max_elapsed_time
    string    最大执行耗时
  top_object_list.max_logical_io
    string    最大逻辑io
  top_object_list.max_logical_reads
    string    最大逻辑读
  top_object_list.max_logical_writes
    string    最大逻辑写
  top_object_list.max_physical_reads
    string    最大物理读
  top_object_list.max_rows
    string    最大返回行
  top_object_list.max_worker_time
    string    最大cpu耗时(单位为毫秒)
  top_object_list.min_elapsed_time
    string    最小执行耗时
  top_object_list.min_logical_io
    string    最小逻辑io
  top_object_list.min_logical_reads
    string    最小逻辑读
  top_object_list.min_logical_writes
    string    最小逻辑写
  top_object_list.min_physical_reads
    string    最小物理读
  top_object_list.min_rows
    string    最小返回行
  top_object_list.min_worker_time
    string    最小cpu耗时(单位为毫秒)
  top_object_list.object_id
    string    对象id
  top_object_list.object_name
    string    对象名
  top_object_list.object_type
    string    对象类型
  top_object_list.plan_generation_num
    string    获取执行计划次数
  top_object_list.row_id
    string    id
  top_object_list.schema_name
    string    模式
  top_object_list.sql_statement
    string    sql文本
  top_object_list.total_elapsed_time
    string    总共执行耗时
  top_object_list.total_logical_io
    string    总共逻辑io
  top_object_list.total_logical_reads
    string    总共逻辑读
  top_object_list.total_logical_writes
    string    总共逻辑写
  top_object_list.total_physical_reads
    string    总共物理读
  top_object_list.total_rows
    string    总返回行
  top_object_list.total_worker_time
    string    总cpu耗时(单位为毫秒)
  top_object_overview_list
    array    总览
  top_object_overview_list.avg_cpu_time
    number    平均cpu耗时(单位为毫秒)
  top_object_overview_list.avg_cpu_time_percentage
    number    平均cpu耗时百分比
  top_object_overview_list.avg_execution_time
    number    平均执行耗时(单位为毫秒)
  top_object_overview_list.avg_execution_time_percentage
    number    平均执行耗时百分比
  top_object_overview_list.avg_logical_io
    number    平均逻辑io
  top_object_overview_list.avg_logical_io_percentage
    number    平均逻辑io百分比
  top_object_overview_list.avg_logical_reads
    number    平均逻辑读
  top_object_overview_list.avg_logical_reads_percentage
    number    平均逻辑读百分比
  top_object_overview_list.avg_logical_writes
    number    平均逻辑写
  top_object_overview_list.avg_logical_writes_percentage
    number    平均逻辑写百分比
  top_object_overview_list.avg_physical_reads
    number    平均物理读
  top_object_overview_list.avg_physical_reads_percentage
    number    平均物理读百分比
  top_object_overview_list.avg_rows
    number    平均返回行
  top_object_overview_list.avg_rows_percentage
    number    平均返回行百分比
  top_object_overview_list.database_name
    string    数据库名
  top_object_overview_list.object_id
    string    对象id
  top_object_overview_list.object_name
    string    对象名称
  top_object_overview_list.object_type
    string    对象类型
  top_object_overview_list.row_id
    string    id
  top_object_overview_list.schema_name
    string    模式
  top_object_overview_list.total_cpu_time
    number    总cpu耗时(单位为毫秒)
  top_object_overview_list.total_cpu_time_percentage
    number    总cpu耗时百分比
  top_object_overview_list.total_execution_count
    number    总执行次数
  top_object_overview_list.total_execution_time
    number    总执行耗时(单位为毫秒)
  top_object_overview_list.total_execution_time_percentage
    number    总执行耗时百分比
  top_object_overview_list.total_logical_io
    number    总逻辑io
  top_object_overview_list.total_logical_io_percentage
    number    总逻辑io百分比
  top_object_overview_list.total_logical_reads
    number    总逻辑读
  top_object_overview_list.total_logical_reads_percentage
    number    总逻辑读百分比
  top_object_overview_list.total_logical_writes
    number    总逻辑写
  top_object_overview_list.total_logical_writes_percentage
    number    总逻辑写百分比
  top_object_overview_list.total_physical_reads
    number    总物理读
  top_object_overview_list.total_physical_reads_percentage
    number    总物理读百分比
  top_object_overview_list.total_rows
    number    总返回行
  top_object_overview_list.total_rows_percentage
    number    总返回行百分比
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "cur_time": 0,
  "top_object_list": [
    {
      "avg_elapsed_time": "100",
      "avg_logical_io": "100",
      "avg_logical_reads": "100",
      "avg_logical_writes": "100",
      "avg_physical_reads": "100",
      "avg_rows": "5",
      "avg_worker_time": "1",
      "database_name": "test",
      "execution_count": "2",
      "last_elapsed_time": "100",
      "last_execution_time": "2025-10-13 19:53:59",
      "last_logical_io": "100",
      "last_logical_reads": "100",
      "last_logical_writes": "100",
      "last_physical_reads": "100",
      "last_rows": "5",
      "last_worker_time": "1",
      "max_elapsed_time": "100",
      "max_logical_io": "100",
      "max_logical_reads": "100",
      "max_logical_writes": "100",
      "max_physical_reads": "100",
      "max_rows": "5",
      "max_worker_time": "1",
      "min_elapsed_time": "100",
      "min_logical_io": "100",
      "min_logical_reads": "100",
      "min_logical_writes": "100",
      "min_physical_reads": "100",
      "min_rows": "5",
      "min_worker_time": "1",
      "object_id": "869578136",
      "object_name": "name",
      "object_type": "SQL_STORED_PROCEDURE",
      "plan_generation_num": "2",
      "row_id": "1",
      "schema_name": "dbo",
      "sql_statement": "SELECT TOP (1000) *  FROM [test].[dbo].[test0103a]",
      "total_elapsed_time": "100",
      "total_logical_io": "100",
      "total_logical_reads": "100",
      "total_logical_writes": "100",
      "total_physical_reads": "100",
      "total_rows": "5",
      "total_worker_time": "1"
    }
  ],
  "top_object_overview_list": [
    {
      "avg_cpu_time": 100,
      "avg_cpu_time_percentage": 0.5,
      "avg_execution_time": 100,
      "avg_execution_time_percentage": 0.5,
      "avg_logical_io": 1000,
      "avg_logical_io_percentage": 0.5,
      "avg_logical_reads": 1000,
      "avg_logical_reads_percentage": 0.5,
      "avg_logical_writes": 1000,
      "avg_logical_writes_percentage": 0.5,
      "avg_physical_reads": 1000,
      "avg_physical_reads_percentage": 0.5,
      "avg_rows": 500,
      "avg_rows_percentage": 0.5,
      "database_name": "test",
      "object_id": "456",
      "object_name": "cc",
      "object_type": "SQL_STORED_PROCEDURE",
      "row_id": "1",
      "schema_name": "dbo",
      "total_cpu_time": 100,
      "total_cpu_time_percentage": 0.5,
      "total_execution_count": 2,
      "total_execution_time": 100,
      "total_execution_time_percentage": 0.5,
      "total_logical_io": 200,
      "total_logical_io_percentage": 0.5,
      "total_logical_reads": 100,
      "total_logical_reads_percentage": 0.5,
      "total_logical_writes": 100,
      "total_logical_writes_percentage": 0.5,
      "total_physical_reads": 100,
      "total_physical_reads_percentage": 0.5,
      "total_rows": 100,
      "total_rows_percentage": 0.5
    }
  ]
}
```
### 错误响应示例（HTTP default）

```json
{
  "error_code": "DBS.200022",
  "error_msg": "实例名称已存在。"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
