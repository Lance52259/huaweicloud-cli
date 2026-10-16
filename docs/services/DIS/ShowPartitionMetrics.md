# ShowPartitionMetrics

本接口用于查询通道指定分区的监控数据。

- 云服务：DIS（DIS）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/streams/{{stream_name}}/partitions/{{partition_id}}/metrics`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --partition_id
    required    string    path    分区编号。
    可定义为如下两种样式：
    - shardId-0000000000
    - 0
    比如一个通道有三个分区，那么分区标识符分别为0, 1, 2，或者shardId-0000000000, shardId-0000000001, shardId-0000000002
  --stream_name
    required    string    path    通道名称。
  --end_time
    required    integer    query    监控结束时间点，10位时间戳。
  --start_time
    required    integer    query    监控开始时间点，10位时间戳。
  --label
    optional    string    query    分区监控指标。（label与label_list必须二选一，label_list与label同时存在时，以label_list为准）
    
    - total_put_bytes_per_partition：分区总输入流量（Byte）
    - total_get_bytes_per_partition：分区总输出流量（Byte）
    - total_put_records_per_partition：分区总输入记录数（个）
    - total_get_records_per_partition：分区总输出记录数（个）
  --label_list
    optional    string    query    使用label用逗号拼接组成，用于批量查询多个label的指标。（label与label_list必须二选一，label_list与label同时存在时，以label_list为准）
```

## 请求示例

1. 执行 `hcloud DIS ShowPartitionMetrics --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DIS ShowPartitionMetrics --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "partition_id": "value",
    "project_id": "value",
    "stream_name": "value"
  },
  "query": {
    "end_time": 1,
    "label": "value",
    "label_list": "value",
    "start_time": 1
  }
}
```

```bash
hcloud DIS ShowPartitionMetrics --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  metrics.dataPoints.[N].timestamp
    integer    时间戳。
  metrics.dataPoints.[N].value
    integer    时间戳对应的监控值。
  metrics.label
    string    监控指标。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
