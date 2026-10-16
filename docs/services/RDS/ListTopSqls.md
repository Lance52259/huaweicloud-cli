# ListTopSqls

查询TOP SQL相关信息。

- 云服务：RDS（RDS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/top-sqls`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言。
  --instance_id
    required    string    path    实例ID。
  --limit
    optional    integer    query    TOP 数量，最大支持15个。
  --offset
    optional    integer    query    -
  --sort_dir
    optional    string    query    排序规则：
    desc： 降序
    asc: 升序
  --sort_key
    optional    string    query    排序字段:
    avg_cpu_time:平均CPU耗时
    total_cpu_time：总CPU耗时
    total_duration_time：总执行时间
    avg_duration_time：平均执行时间
    total_rows：总行数
    avg_rows：平均行数
    total_logical_reads：总逻辑读
    avg_logical_reads：平均逻辑读
  --statement
    optional    string    query    搜索文本内容。
```

## 请求示例

1. 执行 `hcloud RDS ListTopSqls --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RDS ListTopSqls --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "sort_dir": "value",
    "sort_key": "value",
    "statement": "value"
  }
}
```

```bash
hcloud RDS ListTopSqls --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "avg_cpu_time_top_values": [
    {
      "data_type": "AvgWorkerTime",
      "id": "0xb1a8d62fcf665755",
      "value": "294.98"
    }
  ],
  "avg_duration_time_top_values": [
    {
      "data_type": "AvgDuration",
      "id": "0xd9bfe0aeb1b674bf",
      "value": "968.88"
    }
  ],
  "avg_logical_top_values": [
    {
      "data_type": "AvgLogicalReads",
      "id": "0xe2d481769b70e309",
      "value": "81663.00"
    }
  ],
  "avg_rows_top_values": [
    {
      "data_type": "AvgReturnRows",
      "id": "0xe2d481769b70e309",
      "value": "1428.00"
    }
  ],
  "list": [
    {
      "avg_cpu_time": "294.98",
      "avg_cpu_time_percent": "0.9999",
      "avg_duration_time": "779.92",
      "avg_duration_time_percent": "1.0000",
      "avg_logical_reads": "75564.00",
      "avg_logical_reads_percent": "1.0000",
      "avg_logical_write": "41.00",
      "avg_logical_write_percent": "1.0000",
      "avg_physical_reads": "1083.00",
      "avg_physical_reads_percent": "1.0000",
      "avg_rows": "134.00",
      "avg_rows_percent": "1.0000",
      "db_name": "test",
      "execution_count": "1",
      "execution_count_percent": "1.0000",
      "id": "0xb1a8d62fcf665755",
      "last_execution_time": "2025-08-03 10:49:02.267",
      "query": "select * from ::fn_trace_getinfo(default)",
      "statement": "select * from ::fn_trace_getinfo(default)",
      "total_cpu_time": "294",
      "total_cpu_time_percent": "1.0000",
      "total_duration_time": "779",
      "total_duration_time_percent": "1.0000",
      "total_logical_reads": "75564",
      "total_logical_reads_percent": "1.0000",
      "total_logical_write": "41",
      "total_logical_write_percent": "1.0000",
      "total_physical_reads": "1083",
      "total_physical_reads_percent": "1.0000",
      "total_rows": "134",
      "total_rows_percent": "1.0000"
    }
  ],
  "total_count": 1,
  "total_cpu_time_top_values": [
    {
      "data_type": "TotalWorkerTime",
      "id": "0xcb9a020ae719df11",
      "value": "988334.79"
    }
  ],
  "total_duration_time_top_values": [
    {
      "data_type": "TotalDuration",
      "id": "0xcb9a020ae719df11",
      "value": "1003770.19"
    }
  ],
  "total_logical_reads_top_values": [
    {
      "data_type": "TotalLogicalReads",
      "id": "0xcb9a020ae719df11",
      "value": "50701726.00"
    }
  ],
  "total_rows_top_values": [
    {
      "data_type": "TotalReturnRows",
      "id": "0x84798563b8b1721c",
      "value": "1742768.00"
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
