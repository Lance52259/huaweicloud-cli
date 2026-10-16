# ShowMetricData

查询指定时间范围指定指标的指定粒度的监控数据。

curl命令调用示例:
```
curl -v -H "Content-Type:application/json" -X GET "https://ip:port/v1.0/{projectId}/metric-data"
```


- 云服务：ManageOneOCHCS（ManageOneOCHCS）
- 接口版本：v1
- 请求方式：`GET /V1.0/{{project_id}}/metric-data`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --dim.0
    required    string    query    指标的维度，目前最大支持3个维度，key只支持instance_id，维度格式为dim.0=key,value参考弹性云服务器维度。例如dim.0=instance_id,i-12345。
  --filter
    required    string    query    数据聚合方式,max,min,average,sum,variance。
  --from
    required    integer    query    查询数据起始时间。UNIX时间戳，单位毫秒。
  --metric_name
    required    string    query    指标名称。
  --namespace
    required    string    query    命名空间,如 SYS.ECS。
  --period
    required    integer    query    监控数据粒度,取值范围{1:实时数据，300:5分钟粒度，1200:20分钟粒度，3600:1小时粒度，14400:4小时粒度，86400:1天粒度}。
  --to
    required    integer    query    查询数据截止时间UNIX时间戳，单位毫秒。from必须小于to。
  --dim.1
    optional    string    query    指标的维度，目前最大支持3个维度。
  --dim.2
    optional    string    query    指标的维度，目前最大支持3个维度。
  --sequenceType
    optional    string    query    序列类型
```

## 请求示例

1. 执行 `hcloud ManageOneOCHCS ShowMetricData --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneOCHCS ShowMetricData --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "dim.0": "value",
    "dim.1": "value",
    "dim.2": "value",
    "filter": "value",
    "from": 1,
    "metric_name": "value",
    "namespace": "value",
    "period": 1,
    "sequenceType": "value",
    "to": 1
  }
}
```

```bash
hcloud ManageOneOCHCS ShowMetricData --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "datapoints": [
    {
      "average": 0,
      "timestamp": 1450231200000,
      "unit": "%"
    }
  ],
  "metric_name": "cpu_util"
}
```

## 常见错误码

该云服务暂无内置错误码数据。
