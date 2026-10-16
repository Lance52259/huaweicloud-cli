# ShowStreamMetrics

本接口用于查询指定通道的监控数据。

- 云服务：DIS（DIS）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/streams/{{stream_name}}/metrics`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --stream_name
    required    string    path    通道名称。
  --end_time
    required    integer    query    监控结束时间点，10位时间戳。
  --start_time
    required    integer    query    监控开始时间点，10位时间戳。
  --label
    optional    string    query    通道监控指标。（label与label_list必须二选一，label_list与label同时存在时，以label_list为准）
    
    - total_put_bytes_per_stream：总输入流量（Byte）
    - total_get_bytes_per_stream：总输出流量（Byte）
    - total_put_records_per_stream：总输入记录数（个）
    - total_get_records_per_stream：总输出记录数（个）
    - total_put_req_latency：上传请求平均处理时间（毫秒）
    - total_get_req_latency：下载请求平均处理时间（毫秒）
    - total_put_req_suc_per_stream：上传请求成功次数（个）
    - total_get_req_suc_per_stream：下载请求成功次数（个）
    - traffic_control_put：因流控拒绝的上传请求次数 （个）
    - traffic_control_get：因流控拒绝的下载请求次数 （个）
  --label_list
    optional    string    query    使用label用逗号拼接组成，用于批量查询多个label的指标。（label与label_list必须二选一，label_list与label同时存在时，以label_list为准）
```

## 请求示例

1. 执行 `hcloud DIS ShowStreamMetrics --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DIS ShowStreamMetrics --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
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
hcloud DIS ShowStreamMetrics --cli-profile=profileName --cli-jsonInput=request.json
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
  metrics_list.[N].dataPoints.[N].timestamp
    integer    时间戳。
  metrics_list.[N].dataPoints.[N].value
    integer    时间戳对应的监控值。
  metrics_list.[N].label
    string    监控指标。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
