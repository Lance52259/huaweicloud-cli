# ListMetrics

查询监控数据

- 云服务：BCC（BCC）
- 接口版本：v1
- 请求方式：`GET /v1/{{domain_id}}/metrics`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_id
    required    string    path    账号ID
  --end_time
    optional    string    query    查询范围结束时间，例如：2025-03-20T09:31:45Z。
  --name
    optional    string    query    指标名称，取值范围：BCC.VAULT_UTIL,BCC.VAULT_USED,BCC.EVENT
  --region_id
    optional    string    query    RegionID
  --start_time
    optional    string    query    查询范围起始时间，例如：2025-03-20T09:31:45Z。
```

## 请求示例

1. 执行 `hcloud BCC ListMetrics --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud BCC ListMetrics --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "domain_id": "value"
  },
  "query": {
    "end_time": "value",
    "name": "value",
    "region_id": "value",
    "start_time": "value"
  }
}
```

```bash
hcloud BCC ListMetrics --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    指标记录总条数
  datapoints.[N].timestamp
    integer    指标时间，单位毫秒
  datapoints.[N].datapoint.[N].statistic_name
    string    统计维度，例如total,success,failed,
  datapoints.[N].datapoint.[N].value
    number    指标数据取值
  datapoints.[N].datapoint.[N].unit
    string    指标数据的单位，例如：个、GB、%
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "datapoints": [
    {
      "datapoint": [
        {
          "statistic_name": "vault.backup.server.normal",
          "unit": "%",
          "value": 21.09
        },
        {
          "statistic_name": "vault.backup.volume.normal",
          "unit": "%",
          "value": 0
        }
      ],
      "timestamp": 1746576000000
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
