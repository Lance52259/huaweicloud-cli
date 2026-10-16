# ListEdgeSiteMetrics

查看站点容量信息。

- 云服务：CloudPond（CloudPond）
- 接口版本：v1
- 请求方式：`GET /v1/{{domain_id}}/edge-sites/{{site_id}}/metric-data`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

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
