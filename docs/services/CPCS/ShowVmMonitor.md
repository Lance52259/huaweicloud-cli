# ShowVmMonitor

获取密码服务实例与虚拟密码机实例的指标（cpu使用率，内存使用率等指标）。

- 云服务：CPCS（CPCS）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/dew/cpcs/vm-monitor`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --metric_name
    required    string    query    指标名称，有：mem_util，cpu_uttl，network_outgoing_bytes_rate_inband
  --namespace
    required    string    query    所属空间，分别从不同的来源获取监控数据，有：ECS，DHSM
  --filter
    optional    string    query    统计值类型，默认min，默认查询最小值
  --from
    optional    integer    query    查询时间范围的起始时间，毫秒时间戳，默认0，默认查询从三天前。
  --instance_id
    optional    string    query    实例id，默认空字符串，默认查询所有实例。
  --period
    optional    integer    query    统计数据周期，默认0，默认周期为5分钟
  --to
    optional    integer    query    查询时间范围的终止时间，毫秒时间戳，默认0，默认查询到当前时间。
  --vsm_id
    optional    string    query    虚拟机id
```

## 请求示例

1. 执行 `hcloud CPCS ShowVmMonitor --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CPCS ShowVmMonitor --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "filter": "value",
    "from": 1,
    "instance_id": "value",
    "metric_name": "value",
    "namespace": "value",
    "period": 1,
    "to": 1,
    "vsm_id": "value"
  }
}
```

```bash
hcloud CPCS ShowVmMonitor --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  datapoints.[N].max
    number    最大值，未计算默认为0
  datapoints.[N].min
    number    最小值，未计算默认为0
  datapoints.[N].average
    number    平均值，未计算默认为0
  datapoints.[N].sum
    number    综合，未计算默认为0
  datapoints.[N].variance
    number    方差，未计算默认为0
  datapoints.[N].timestamp
    integer    毫秒时间戳
  datapoints.[N].unit
    string    数据单位，比如%，个
  metric_name
    string    指标名称，比如:cpu_util
  max
    number    最大值，未计算默认为0
  average
    number    平均值，未计算默认为0
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "average": 0,
  "datapoints": [
    {
      "average": 0,
      "max": 0,
      "min": 80,
      "sum": 0,
      "timestamp": 1736933523900,
      "unit": "%",
      "variance": 0
    },
    {
      "average": 0,
      "max": 0,
      "min": 0,
      "sum": 0,
      "timestamp": 1736937123900,
      "unit": "%",
      "variance": 0
    },
    {
      "average": 0,
      "max": 0,
      "min": 0,
      "sum": 0,
      "timestamp": 1737019923900,
      "unit": "%",
      "variance": 0
    }
  ],
  "max": 0,
  "metric_name": "cpu_util"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
