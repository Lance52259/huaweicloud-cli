# ShowV2StorageMetrics

查询存储监控数据。此接口为同步接口，无配套使用接口和特殊场景。

- 云服务：AIDataLake（AIDataLake）
- 接口版本：v2
- 请求方式：`POST /v2/workspaces/{{workspace_id}}/storages/metrics`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --workspace_id
    required    string    path    **参数解释**：**参数解释**：工作空间ID，可通过[获取工作空间ID](aidatalake_02_0044.xml)获取。
    **约束限制**：不涉及。 
    **取值范围**：长度为32-36个字符，支持大小写英文字母、数字、连字符。
    **默认取值**：不涉及。
  --[N].end_time
    optional    integer    body    **参数解释**：结束时间。
    **约束限制**：不涉及。
    **取值范围**：时间戳，单位秒。
    **默认取值**：不涉及。
  --[N].filter
    optional    string    body    **参数解释**：数据聚合的方式。 
    **约束限制**：不涉及。
    **取值范围**：
      - average：平均值。
      - variance：方差。
      - min：最小值。
      - max：最大值。
      - sum：求和。
    **默认取值**：average。
  --[N].metrics.[N]
    optional    array<string>    body    **参数解释**：指标名称。
    **取值范围**：
      - client_connections：客户端连接数。
      - total_io_bytes：总带宽。
      - iops：IOPS。
      - used_capacity：已用容量。
      - used_capacity_percent：容量使用率。
      - data_read_io_bytes：读带宽。
      - data_write_io_bytes：写带宽。
      - metadata_io_bytes：元数据读写带宽。
      - used_inode：已用inode数。
      - used_inode_percent：inode使用率。
  --[N].start_time
    optional    integer    body    **参数解释**：开始时间。
    **约束限制**：不涉及。
    **取值范围**：时间戳，单位秒。
    **默认取值**：不涉及。
  --[N].step
    optional    integer    body    **参数解释**：查询时间步长。
    **约束限制**：不涉及。
    **取值范围**：单位秒。
      - 60：每分钟一个点。
      - 3600：每1小时一个点。
      - 86400：每天一个点。
    **默认取值**：60。
  --[N].storage_id
    optional    string    body    **参数解释**：存储资源ID。
    **取值范围**：长度为1~64的英文字符、数字和中划线的组合。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud AIDataLake ShowV2StorageMetrics --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AIDataLake ShowV2StorageMetrics --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "end_time": 1630386780,
    "filter": "max",
    "metrics": [
      {}
    ],
    "start_time": 1630386780,
    "step": 60,
    "storage_id": "string"
  },
  "path": {
    "workspace_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud AIDataLake ShowV2StorageMetrics --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].storage_id
    string    **参数解释**：存储资源池id。
  [N].metrics.[N].unit
    string    **参数解释**：指标单位。
    **取值范围**：
      - Count：数量。
      - Byte/s：字节每秒。
      - Byte：字节。
      - %：百分比。
  [N].metrics.[N].datapoints.[N].value
    number    **参数解释**：指标值。
    **取值范围**：不涉及。
  [N].metrics.[N].datapoints.[N].timestamp
    integer    **参数解释**：数据时间（秒）。
    **取值范围**：不涉及。
  [N].metrics.[N].metric_name
    string    **参数解释**：指标名称。
    **取值范围**：
      - client_connections：客户端连接数。
      - iops：IOPS。
      - total_io_bytes：总带宽统计。
      - data_read_io_bytes：读带宽统计。
      - data_write_io_bytes：写带宽统计。
      - metadata_io_bytes：元数据读写带宽统计。
      - used_capacity：容量使用量统计。
      - used_capacity_percent：容量使用率统计。
      - used_inode：Inode使用统计。
      - used_inode_percent：Inode使用率统计。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "metrics": [
      {
        "datapoints": [
          {
            "timestamp": 1781675340,
            "value": 20.5
          }
        ],
        "metric_name": "client_connections",
        "unit": "Count"
      }
    ],
    "storage_id": "2d9c91ce-5afc-4fd5-93de-8509909fd49c"
  }
]
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "AIDataLake.00010151",
  "error_msg": "Parameter value is invalid.",
  "solution_msg": "Please input valid parameter value."
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "AIDataLake.01011003",
  "error_msg": "auth token not exists in header",
  "solution_msg": "Please check if auth token is included in the request header."
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "AIDataLake.01011005",
  "error_msg": "current account has no permission",
  "solution_msg": "Please connect administrators to add permission."
}
```
### 错误响应示例（HTTP 408）

```json
{
  "error_code": "common.00000408",
  "error_msg": "timeout exception occurred",
  "solution_msg": "Try again later. If the problem persists, contact technical support."
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "AIDataLake.01010001",
  "error_msg": "Internal system error",
  "solution_msg": "Contact operations for analysis."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
