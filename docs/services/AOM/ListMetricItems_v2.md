# ListMetricItems

该接口用于查询系统当前可监控的指标列表，可以指定指标命名空间、指标名称、维度、所属资源的编号（格式为：resType_resId），分页查询的起始位置和返回的最大记录条数。

- 云服务：AOM（AOM）
- 接口版本：v2
- 请求方式：`POST /v1/{{project_id}}/ams/metrics`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    string    query    用于限制本次返回的结果数据条数。
    取值范围(0,1000]，默认值为1000。
  --start
    optional    string    query    分页查询起始位置，为非负整数。
  --type
    optional    string    query    指标查询方式。
  --inventoryId
    optional    string    body    资源编号，格式为resType_resId。其中resType部分的枚举值为：host，application，instance， container，process，network，storage， volume。当URI参数中的type取值为“inventory”时，通过该参数查询关联的指标，不再使用metricItems数组中的信息。
  --metricItems.[N].dimensions.[N].name
    optional    string    body    维度名称。
  --metricItems.[N].dimensions.[N].value
    optional    string    body    维度取值。
  --metricItems.[N].metricName
    optional    string    body    指标名称。名称长度取值范围为1~255个字符。取值范围：AOM提供的基础指标，cpuUsage、cpuCoreUsed等。cpuUsage：cpu使用率；cpuCoreUsed：cpu内核占用；用户上报的自定义指标名称。
  --metricItems.[N].namespace
    optional    string    body    指标命名空间。取值范围：PAAS.CONTAINER：组件指标、实例指标、进程指标和容器指标的命名空间，PAAS.NODE： 主机指标、网络指标、磁盘指标和文件系统指标的命名空间，PAAS.SLA：SLA指标的命名空间，PAAS.AGGR：集群指标的命名空间，CUSTOMMETRICS：默认的自定义指标的命名空间。
```

## 请求示例

1. 执行 `hcloud AOM ListMetricItems/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AOM ListMetricItems/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "inventoryId": "value",
    "metricItems": [
      {
        "dimensions": [
          {
            "name": "value",
            "value": "value"
          }
        ],
        "metricName": "value",
        "namespace": "value"
      }
    ]
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": "value",
    "start": "value",
    "type": "value"
  }
}
```

```bash
hcloud AOM ListMetricItems/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  metaData.count
    integer    当前返回结果条数。
  metaData.offset
    integer    下一个开始的标记，用于分页，null表示无更多数据。
  metaData.total
    integer    总条数。
  metaData.nextToken
    integer    偏移量。
  metrics.[N].dimensions.[N].name
    string    维度名称。
  metrics.[N].dimensions.[N].value
    string    维度取值。
  metrics.[N].dimensionvaluehash
    string    指标哈希值。
  metrics.[N].metricName
    string    指标名称。
  metrics.[N].namespace
    string    命名空间。
  metrics.[N].unit
    string    指标单位。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "errorCode": "SVCSTG_AMS_2000000",
  "errorMessage": "success",
  "metaData": {
    "count": 1,
    "nextToken": null,
    "offset": 1,
    "total": 1
  },
  "metrics": [
    {
      "dimensions": [
        {
          "name": "appName",
          "value": "aomApp"
        }
      ],
      "metricName": "aom_process_cpu_usage",
      "namespace": "PAAS.CONTAINER",
      "unit": "Percent"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
