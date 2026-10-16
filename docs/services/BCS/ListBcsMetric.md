# ListBcsMetric

该接口用于查询BCS服务的监控数据，可以指定相应的指标名称。

- 云服务：BCS（BCS）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/blockchains/{{blockchain_id}}/metric/list`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --blockchain_id
    required    string    path    区块链服务id
  --metric_names.[N]
    optional    array<string>    body    指标列表 取值范围
    cpuUsage：CPU使用率
    diskUsedRate：磁盘使用率
    memUsedRate：物理内存使用率
    sendBytesRate：上行Bps
    recvBytesRate：下行Bps
    cpuCoreLimit：CPU内核总量
    cpuCoreUsed：CPU内核占用
    totalMem：物理内存总量
    freeMem：可用物理内存
    diskCapacity：磁盘空间容量
    diskAvailableCapacity：可用磁盘空间
    默认值：前5项
```

## 请求示例

1. 执行 `hcloud BCS ListBcsMetric --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud BCS ListBcsMetric --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "metric_names": [
      {}
    ]
  },
  "path": {
    "blockchain_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud BCS ListBcsMetric --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  metrics.[N].metric.namespace
    string    命名空间
  metrics.[N].metric.metricName
    string    指标名称
  metrics.[N].metric.dimensions.[N].name
    string    维度名称。
  metrics.[N].metric.dimensions.[N].value
    string    维度取值。
  metrics.[N].dataPoints.[N].timestamp
    integer    时间戳。
  metrics.[N].dataPoints.[N].unit
    string    指标单位。
  metrics.[N].dataPoints.[N].statistics.[N].statistic
    string    统计方式。
  metrics.[N].dataPoints.[N].statistics.[N].value
    number    统计结果。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "metrics": [
    {
      "dataPoints": [
        {
          "statistics": [
            {
              "statistic": "maximum",
              "value": "23"
            }
          ],
          "timestamp": 1467892800000,
          "unit": "Percent"
        }
      ],
      "metric": {
        "dimensions": [
          {
            "name": "ghi",
            "value": "lmn"
          }
        ],
        "metricName": "def",
        "namespace": "abc"
      }
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "BCS.4001108",
  "error_msg": "metric names is wrong"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "BCS.4010401",
  "error_msg": "Incorrect token or token resolution failed"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "BCS.4030403",
  "error_msg": "No permissions to request this method"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "BCS.4040404",
  "error_msg": "Not Found:the url is not found"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "BCS.5000500",
  "error_msg": "Internal Server Error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
