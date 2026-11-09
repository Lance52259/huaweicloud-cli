# ListEdgeSiteMetrics

查看站点容量信息。

- 云服务：CloudPond（CloudPond）
- 接口版本：v1
- 请求方式：`GET /v1/{{domain_id}}/edge-sites/{{site_id}}/metric-data`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --domain_id
    required    string    path    path中租户的账号ID
  --site_id
    required    string    path    边缘小站ID
  --dim
    optional    string    query    指定维度查询
    - site_id: 按站点维度，查询站点下计算、存储资源容量信息
    - flavor: 按规格维度，查询站点下各flavor的计算资源使用情况
    - storage: 按存储维度，查询站点下各存储资源类型的使用情况
    - flavor_capacity: 按规格容量维度，查询站点下各规格可发放数量预测
    - storage_pool：按存储池维度，查询站点下各存储池的使用情况
```

## 请求示例

```bash
hcloud CloudPond ListEdgeSiteMetrics/v1 --cli-profile=profileName --domain_id=value --site_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  metric_data.[N].name
    string    监控指标名称，当前包含指标：
    - cpu_used：该维度vCPU已使用核数，单位：个，支持维度：site_id，flavor
    - cpu_available_total：用户可使用该维度vCPU总核数，单位：个，支持维度：site_id，flavor
    - cpu_total：该维度vCPU总核数（包含HA等预留核数），单位：个，支持维度：site_id，flavor
    - memory_used：该维度内存已使用量，单位：Gb，支持维度：site_id，flavor
    - memory_available_total：用户可使用该维度内存总量，单位：Gb，支持维度：site_id，flavor
    - memory_total：该维度内存总量（包含HA等预留内存量），单位：Gb，支持维度：site_id，flavor
    - capacity_used：该维度块存储资源已使用量，单位：GiB，支持维度：site_id，storage
    - capacity_available_total：用户可使用该维度块存储资源总容量（用户订购开通的存储容量），单位：GiB，支持维度：site_id，storage
    - capacity_total：当前已订购的资源场景下该维度块存储资源最大容量（订购资源包含的存储容量可能大于用户已开通容量），单位：GiB，支持维度：site_id，storage
    - available：该维度对应规格剩余可发放数量，单位：台，支持维度：flavor_capacity
  metric_data.[N].value
    integer    监控值
  metric_data.[N].read_at
    string    记录更新时间
  metric_data.[N].dimension.name
    string    维度名称
  metric_data.[N].dimension.value
    string    维度值
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "metric_data": [
    {
      "dimension": {
        "name": "site_id",
        "value": "7db2702e-4d18-478f-856b-11cbcf5f1dbc"
      },
      "name": "cpu_used",
      "read_at": "2022-04-28T08:15:00.428Z",
      "value": 136
    },
    {
      "dimension": {
        "name": "site_id",
        "value": "7db2702e-4d18-478f-856b-11cbcf5f1dbc"
      },
      "name": "cpu_total",
      "read_at": "2022-04-28T08:15:00.428Z",
      "value": 184
    },
    {
      "dimension": {
        "name": "site_id",
        "value": "7db2702e-4d18-478f-856b-11cbcf5f1dbc"
      },
      "name": "memory_used",
      "read_at": "2022-04-28T08:15:00.428Z",
      "value": 272
    },
    {
      "dimension": {
        "name": "site_id",
        "value": "7db2702e-4d18-478f-856b-11cbcf5f1dbc"
      },
      "name": "memory_total",
      "read_at": "2022-04-28T08:15:00.428Z",
      "value": 648
    },
    {
      "dimension": {
        "name": "site_id",
        "value": "7db2702e-4d18-478f-856b-11cbcf5f1dbc"
      },
      "name": "capacity_used",
      "read_at": "2022-04-28T08:15:00.501Z",
      "value": 5707
    },
    {
      "dimension": {
        "name": "site_id",
        "value": "7db2702e-4d18-478f-856b-11cbcf5f1dbc"
      },
      "name": "capacity_total",
      "read_at": "2022-04-28T08:15:00.501Z",
      "value": 113090
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
