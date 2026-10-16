# ShowBatchMetricData

批量查询指定时间范围指定指标的指定粒度的监控数据。

curl命令调用示例:
```
curl -v -H "Content-Type:application/json" -X POST "https://ip:port/v1.0/{projectId}/batch-query-metric-data"
```


- 云服务：ManageOneOCHCS（ManageOneOCHCS）
- 接口版本：v1
- 请求方式：`POST /V1.0/{{project_id}}/batch-query-metric-data`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --filter
    required    string    body    数据聚合方式,max,min,average,sum,variance。
  --from
    required    integer    body    查询数据起始时间。UNIX时间戳，单位毫秒。
  --metrics.[N].dimensions.[N].name
    required    string    body    告警描述，只能包含0-9/az/A-Z/_/-或汉字，长度0-256。
  --metrics.[N].dimensions.[N].value
    required    string    body    告警描述，只能包含0-9/az/A-Z/_/-或汉字，长度0-256。
  --metrics.[N].metric_name
    required    string    body    指标名称，必须以字母开头，只能包含0-9/a-z/AZ/_，长度最短为1，最大为64。
  --metrics.[N].namespace
    required    string    body    指标命名空间，必须以字母开头，只能包含0-9/a-z/AZ/_，总长度最短为3，最大为32。
  --period
    required    integer    body    监控数据粒度,取值范围{1:实时数据，300:5分钟粒度，1200:20分钟粒度，3600:1小时粒度，14400:4小时粒度，86400:1天粒度}。
  --to
    required    integer    body    查询数据截止时间UNIX时间戳，单位毫秒。from必须小于to。
```

## 请求示例

1. 执行 `hcloud ManageOneOCHCS ShowBatchMetricData --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneOCHCS ShowBatchMetricData --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "filter": "value",
    "from": 1,
    "metrics": [
      {
        "dimensions": [
          {
            "name": "value",
            "value": "value"
          }
        ],
        "metric_name": "value",
        "namespace": "value"
      }
    ],
    "period": 1,
    "to": 1
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud ManageOneOCHCS ShowBatchMetricData --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "metrics": [
    {
      "datapoints": [
        {
          "average": 0,
          "timestamp": 1484401920000
        },
        {
          "average": 1,
          "timestamp": 1484407920000
        }
      ],
      "dimensions": [
        {
          "name": "instance_id",
          "value": "33328f02-3814-422e-b688-bfdba93d4050"
        }
      ],
      "metric_name": "cpu_util",
      "namespace": "MINE.APP",
      "unit": "request/s"
    },
    {
      "datapoints": [
        {
          "average": 2.3,
          "timestamp": 1484401920000
        },
        {
          "average": 1.2,
          "timestamp": 1484407920000
        }
      ],
      "dimensions": [
        {
          "name": "instance_id",
          "value": "33328f02-3814-422e-b688-bfdba93d4051"
        }
      ],
      "metric_name": "cpu_util",
      "namespace": "MINE.APP",
      "unit": "request/s"
    }
  ]
}
```

## 常见错误码

该云服务暂无内置错误码数据。
