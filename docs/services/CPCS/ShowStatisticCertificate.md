# ShowStatisticCertificate

获取CPCS中证书分布统计信息

- 云服务：CPCS（CPCS）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/dew/cpcs/certificate/statistic`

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

1. 执行 `hcloud CPCS ShowStatisticCertificate --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CPCS ShowStatisticCertificate --skeleton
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
hcloud CPCS ShowStatisticCertificate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  metric_name
    string    资源名称
  certificate_classified_counts.[N].count
    integer    总数量
  certificate_classified_counts.[N].tenant_id
    string    租户ID
  certificate_classified_counts.[N].cluster_id
    string    集群ID
  certificate_classified_counts.[N].server_type
    string    服务类型
  certificate_classified_counts.[N].certificate_type
    integer    证书类型
  certificate_classified_counts.[N].algorithm_type
    integer    算法类型
  certificate_counts_by_server_type.[N].count
    integer    总数量
  certificate_counts_by_server_type.[N].tenant_id
    string    租户ID
  certificate_counts_by_server_type.[N].cluster_id
    string    集群ID
  certificate_counts_by_server_type.[N].server_type
    string    服务类型
  certificate_counts_by_server_type.[N].certificate_type
    integer    证书类型
  certificate_counts_by_server_type.[N].algorithm_type
    integer    算法类型
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "certificate_classified_counts": [
    {
      "algorithm_type": 0,
      "certificate_type": 0,
      "cluster_id": "7a132653d38b4f66a4839d10a6dc785f",
      "count": 1,
      "server_type": "SSL_VPN",
      "tenant_id": "3bab8e245e854f68af5967c00dd43127"
    }
  ],
  "certificate_counts_by_server_type": [
    {
      "algorithm_type": 0,
      "certificate_type": 1,
      "cluster_id": null,
      "count": 4,
      "server_type": "SSL_VPN",
      "tenant_id": null
    }
  ],
  "metric_name": "证书分布"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
