# ShowStatisticResource

获取CPCS中资源总量统计信息

- 云服务：CPCS（CPCS）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/dew/cpcs/resource/statistic`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --algorithm
    optional    string    query    算法，有：“sm2”,"rsa"
  --algorithm_type
    optional    string    query    算法类型，0：国密算法，1：国际算法
  --app_id
    optional    string    query    应用id，默认为空，默认查询所有app
  --certificate_type
    optional    string    query    证书类型，0：根证书，1：业务证书
  --cluster_id
    optional    string    query    集群id，默认为空，默认查询所有集群
  --filter
    optional    string    query    统计值，默认为min:最小值
  --from
    optional    integer    query    查询的初始时间戳，毫秒级时间戳，默认查询前三天
  --period
    optional    integer    query    统计周期，默认为1，五分钟为一个周期
  --server_type
    optional    string    query    密码服务类型
  --to
    optional    integer    query    查询的终止时间戳，毫秒级时间戳，默认查询到当前时间
```

## 请求示例

1. 执行 `hcloud CPCS ShowStatisticResource --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CPCS ShowStatisticResource --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "algorithm": "value",
    "algorithm_type": "value",
    "app_id": "value",
    "certificate_type": "value",
    "cluster_id": "value",
    "filter": "value",
    "from": 1,
    "period": 1,
    "server_type": "value",
    "to": 1
  }
}
```

```bash
hcloud CPCS ShowStatisticResource --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  metric_name
    string    资源名称
  datapoints.[N].data
    integer    数据
  datapoints.[N].count
    integer    数量
  datapoints.[N].api_name
    string    接口名称
  datapoints.[N].tenant_id
    string    租户ID
  datapoints.[N].cluster_id
    string    集群ID
  datapoints.[N].server_type
    string    服务类型
  total_count
    integer    总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "datapoints": [
    {
      "api_name": "vpnThroughputRNumStatistic",
      "cluster_id": "3943ef7608a541caa28a5962f6e3ec19",
      "count": 0,
      "data": 16,
      "server_type": "SSL_VPN",
      "tenant_id": "3bab8e245e854f68af5967c00dd43127"
    },
    {
      "api_name": "vpnThroughputSNumStatistic",
      "cluster_id": "3943ef7608a541caa28a5962f6e3ec19",
      "count": 0,
      "data": 48,
      "server_type": "SSL_VPN",
      "tenant_id": "3bab8e245e854f68af5967c00dd43127"
    }
  ],
  "metric_name": "资源分布",
  "total_count": 64
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
