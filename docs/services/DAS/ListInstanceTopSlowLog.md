# ListInstanceTopSlowLog

查询实例的TOP慢SQL列表

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/top-slow-log`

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
    required    string    path    实例ID
  --end_at
    required    integer    query    结束时间
  --num
    required    integer    query    TOP数量
  --start_at
    required    integer    query    开始时间
```

## 请求示例

1. 执行 `hcloud DAS ListInstanceTopSlowLog --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DAS ListInstanceTopSlowLog --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "end_at": 1,
    "num": 1,
    "start_at": 1
  }
}
```

```bash
hcloud DAS ListInstanceTopSlowLog --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  top_execute_slow_logs.[N].template_id
    string    SQL模板ID
  top_execute_slow_logs.[N].template
    string    SQL模板
  top_execute_slow_logs.[N].databases.[N]
    array<string>    数据库名称
  top_execute_slow_logs.[N].times
    integer    执行次数
  top_execute_slow_logs.[N].avg_query_time
    number    平均执行时间
  top_execute_slow_logs.[N].max_query_time
    number    最大执行时间
  top_execute_slow_logs.[N].avg_rows_examined
    number    平均扫描行数
  top_execute_slow_logs.[N].sum_rows_examined
    number    扫描行数总和
  top_execute_slow_logs.[N].avg_rows_sent
    number    平均返回行数
  top_avg_query_time_slow_logs.[N].template_id
    string    SQL模板ID
  top_avg_query_time_slow_logs.[N].template
    string    SQL模板
  top_avg_query_time_slow_logs.[N].databases.[N]
    array<string>    数据库名称
  top_avg_query_time_slow_logs.[N].times
    integer    执行次数
  top_avg_query_time_slow_logs.[N].avg_query_time
    number    平均执行时间
  top_avg_query_time_slow_logs.[N].max_query_time
    number    最大执行时间
  top_avg_query_time_slow_logs.[N].avg_rows_examined
    number    平均扫描行数
  top_avg_query_time_slow_logs.[N].sum_rows_examined
    number    扫描行数总和
  top_avg_query_time_slow_logs.[N].avg_rows_sent
    number    平均返回行数
  top_max_query_time_slow_logs.[N].template_id
    string    SQL模板ID
  top_max_query_time_slow_logs.[N].template
    string    SQL模板
  top_max_query_time_slow_logs.[N].databases.[N]
    array<string>    数据库名称
  top_max_query_time_slow_logs.[N].times
    integer    执行次数
  top_max_query_time_slow_logs.[N].avg_query_time
    number    平均执行时间
  top_max_query_time_slow_logs.[N].max_query_time
    number    最大执行时间
  top_max_query_time_slow_logs.[N].avg_rows_examined
    number    平均扫描行数
  top_max_query_time_slow_logs.[N].sum_rows_examined
    number    扫描行数总和
  top_max_query_time_slow_logs.[N].avg_rows_sent
    number    平均返回行数
  rows_examined_exceeding.[N].template_id
    string    SQL模板ID
  rows_examined_exceeding.[N].template
    string    SQL模板
  rows_examined_exceeding.[N].databases.[N]
    array<string>    数据库名称
  rows_examined_exceeding.[N].times
    integer    执行次数
  rows_examined_exceeding.[N].avg_query_time
    number    平均执行时间
  rows_examined_exceeding.[N].max_query_time
    number    最大执行时间
  rows_examined_exceeding.[N].avg_rows_examined
    number    平均扫描行数
  rows_examined_exceeding.[N].sum_rows_examined
    number    最大执行时间
  rows_examined_exceeding.[N].avg_rows_sent
    number    平均返回行数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "rows_examined_exceeding": [],
  "top_avg_query_time_slow_logs": [
    {
      "avg_query_time": 6.429124786740258,
      "avg_rows_examined": 0,
      "avg_rows_sent": 1,
      "databases": [],
      "max_query_time": 10,
      "sum_rows_examined": 0,
      "template": "SELECT sleep(?);",
      "template_id": "1D7880577913B207",
      "times": 21
    }
  ],
  "top_execute_slow_logs": [
    {
      "avg_query_time": 6.429124786740258,
      "avg_rows_examined": 0,
      "avg_rows_sent": 1,
      "databases": [],
      "max_query_time": 10,
      "sum_rows_examined": 0,
      "template": "SELECT sleep(?);",
      "template_id": "1D7880577913B207",
      "times": 21
    }
  ],
  "top_max_query_time_slow_logs": [
    {
      "avg_query_time": 6.429124786740258,
      "avg_rows_examined": 0,
      "avg_rows_sent": 1,
      "databases": [],
      "max_query_time": 10,
      "sum_rows_examined": 0,
      "template": "SELECT sleep(?);",
      "template_id": "1D7880577913B207",
      "times": 21
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
