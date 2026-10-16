# ListServerMetricData

查询指定时间范围指定指标的指定粒度的监控数据，可以通过参数指定需要查询的数据维度。

- 云服务：WorkspaceApp（WorkspaceApp）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/app-servers/server-metric-data/{{server_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --server_id
    required    string    path    服务器唯一标识。
  --filter
    required    string    query    数据聚合方式，支持的聚合方式如下:  - average：聚合周期内指标数据的平均值。  - max：聚合周期内指标数据的最大值。  - min：聚合周期内指标数据的最小值。  - sum：聚合周期内指标数据的求和值。  - variance：聚合周期内指标数据的方差。
  --from
    required    string    query    查询数据起始时间，UNIX时间戳，单位毫秒。
  --metric_name
    required    string    query    监控查询指标名称:  - SYS.ECS命名空间的指标名称,请参考帮助文档：“[弹性云服务器支持的基础监控指标](https://support.huaweicloud.com/usermanual-ecs/ecs_03_1002.html)”。  - AGT.ECS命名空间的指标名称,请参考帮助文档：“[操作系统监控指标：GPU](https://support.huaweicloud.com/usermanual-ecs/ecs_03_1003.html#section11)”。
  --namespace
    required    string    query    服务的命名空间：例如 "SYS.ECS/AGT.ECS"，当namespace为AGT.ECS，则查询GPU监控指标：  - SYS.ECS：弹性云服务器的基础监控指标。  - AGT.ECS：弹性云服务器操作系统监控的监控指标（GPU指标）。
  --period
    required    integer    query    监控数据粒度。 取值范围：  - 1: 实时数据。  - 300: 5分钟粒度。  - 1200: 20分钟粒度。  - 3600: 1小时粒度。  - 14400: 4小时粒度。  - 86400: 1天粒度。
  --to
    required    string    query    查询数据截止时间UNIX时间戳，单位毫秒。from必须小于to。
```

## 请求示例

1. 执行 `hcloud WorkspaceApp ListServerMetricData --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud WorkspaceApp ListServerMetricData --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value",
    "server_id": "value"
  },
  "query": {
    "filter": "value",
    "from": "value",
    "metric_name": "value",
    "namespace": "value",
    "period": 1,
    "to": "value"
  }
}
```

```bash
hcloud WorkspaceApp ListServerMetricData --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  server_metrics.[N].metric_name
    string    监控指标名称。
  server_metrics.[N].datapoints.[N].average
    number    聚合周期内指标数据的平均值。
  server_metrics.[N].datapoints.[N].max
    number    聚合周期内指标数据的最大值。
  server_metrics.[N].datapoints.[N].min
    number    聚合周期内指标数据的最小值。
  server_metrics.[N].datapoints.[N].sum
    number    聚合周期内指标数据的求和值。
  server_metrics.[N].datapoints.[N].variance
    number    聚合周期内指标数据的方差。
  server_metrics.[N].datapoints.[N].timestamp
    integer    指标采集时间，UNIX时间戳，单位毫秒。
  server_metrics.[N].datapoints.[N].unit
    string    指标单位。
  server_metrics.[N].dimension_value
    string    维度值，仅查询GPU监控信息时有值。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "server_metrics": [
    {
      "datapoints": [
        {
          "average": 0.23,
          "timestamp": 1442341200000,
          "unit": "%"
        }
      ],
      "dimension_value": "2e84018fc8b4484b94e89aae212fe615",
      "metric_name": "gpu_usage_encoder"
    },
    {
      "datapoints": [
        {
          "average": 0.23,
          "timestamp": 1442341200000,
          "unit": "%"
        }
      ],
      "dimension_value": "7784018fc8b4484b94e89aae212fe455",
      "metric_name": "gpu_usage_encoder"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
