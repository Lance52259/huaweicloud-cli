# ListMetricData

查询指定时间范围指定指标的指定粒度的监控数据，可以通过参数指定需要查询的数据维度。

- 云服务：APIG（APIG）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/apigw/instances/{{instance_id}}/metric-data`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID，在API网关控制台的“实例信息”中获取。
  --dim
    required    string    query    指标维度
    - inbound_eip：入口公网带宽，仅ELB类型实例支持
    - outbound_eip：出口公网带宽
  --filter
    required    string    query    数据聚合方式。
    - average：聚合周期内指标数据的平均值。
    - max：聚合周期内指标数据的最大值。
    - min：聚合周期内指标数据的最小值。
    - sum：聚合周期内指标数据的求和值。
    - variance：聚合周期内指标数据的方差。
  --from
    required    string    query    查询数据起始时间，UNIX时间戳，单位毫秒。
  --metric_name
    required    string    query    指标名称
    - upstream_bandwidth：出网带宽
    - downstream_bandwidth：入网带宽
    - upstream_bandwidth_usage：出网带宽使用率
    - downstream_bandwidth_usage：入网带宽使用率
    - up_stream：出网流量
    - down_stream：入网流量
  --period
    required    integer    query    监控数据粒度。
    - 1：实时数据
    - 300：5分钟粒度
    - 1200：20分钟粒度
    - 3600：1小时粒度
    - 14400：4小时粒度
    - 86400：1天粒度
  --to
    required    string    query    查询数据截止时间UNIX时间戳，单位毫秒。from必须小于to。
```

## 请求示例

1. 执行 `hcloud APIG ListMetricData/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud APIG ListMetricData/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "dim": "value",
    "filter": "value",
    "from": "value",
    "metric_name": "value",
    "period": 1,
    "to": "value"
  }
}
```

```bash
hcloud APIG ListMetricData/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  datapoints.[N].average
    integer    聚合周期内指标数据的平均值，仅当请求参数filter字段值为average时支持。
  datapoints.[N].max
    integer    聚合周期内指标数据的最大值，仅当请求参数filter字段值为max时支持。
  datapoints.[N].min
    integer    聚合周期内指标数据的最小值，仅当请求参数filter字段值为min时支持。
  datapoints.[N].sum
    integer    聚合周期内指标数据的求和值，仅当请求参数filter字段值为sum时支持。
  datapoints.[N].variance
    integer    聚合周期内指标数据的方差，仅当请求参数filter字段值为variance时支持。
  datapoints.[N].timestamp
    integer    指标采集时间，UNIX时间戳，单位毫秒。
  datapoints.[N].unit
    string    指标单位。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "datapoints": [
    {
      "average": 5,
      "timestamp": 1665304920000,
      "unit": "Byte"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "APIG.2012",
  "error_msg": "Invalid parameter value,parameterName:api_id. Please refer to the support documentation"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "APIG.1002",
  "error_msg": "Incorrect token or token resolution failed"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "APIG.1005",
  "error_msg": "No permissions to request this method"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "APIG.3002",
  "error_msg": "API 39bce6d25a3f470e8cf7b2c97174f7d9 does not exist"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "APIG.9999",
  "error_msg": "System error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
