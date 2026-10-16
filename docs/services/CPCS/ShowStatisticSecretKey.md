# ShowStatisticSecretKey

获取CPCS中密钥分布统计信息

- 云服务：CPCS（CPCS）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/dew/cpcs/secret-key/statistic`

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

1. 执行 `hcloud CPCS ShowStatisticSecretKey --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CPCS ShowStatisticSecretKey --skeleton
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
hcloud CPCS ShowStatisticSecretKey --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_count
    integer    总数量
  invalid_count
    integer    无效数量
  valid_count
    integer    有效数量
  key_counts_by_service_type.[N].total_count
    integer    总数
  key_counts_by_service_type.[N].valid_count
    integer    有效数量
  key_counts_by_service_type.[N].invalid_count
    integer    无效数量
  key_counts_by_service_type.[N].tenant_id
    string    租户ID
  key_counts_by_service_type.[N].cluster_id
    string    集群ID
  key_counts_by_service_type.[N].cluster_name
    string    集群名称
  key_counts_by_service_type.[N].server_type
    string    服务类型
  key_counts_by_service_type.[N].algorithm
    string    算法
  key_counts_by_algorithm.[N].total_count
    integer    总数
  key_counts_by_algorithm.[N].valid_count
    integer    有效数量
  key_counts_by_algorithm.[N].invalid_count
    integer    无效数量
  key_counts_by_algorithm.[N].tenant_id
    string    租户ID
  key_counts_by_algorithm.[N].cluster_id
    string    集群ID
  key_counts_by_algorithm.[N].cluster_name
    string    集群名称
  key_counts_by_algorithm.[N].server_type
    string    服务类型
  key_counts_by_algorithm.[N].algorithm
    string    算法
  key_counts_by_algorithm_and_cluster.[N].total_count
    integer    总数
  key_counts_by_algorithm_and_cluster.[N].valid_count
    integer    有效数量
  key_counts_by_algorithm_and_cluster.[N].invalid_count
    integer    无效数量
  key_counts_by_algorithm_and_cluster.[N].tenant_id
    string    租户ID
  key_counts_by_algorithm_and_cluster.[N].cluster_id
    string    集群ID
  key_counts_by_algorithm_and_cluster.[N].cluster_name
    string    集群名称
  key_counts_by_algorithm_and_cluster.[N].server_type
    string    服务类型
  key_counts_by_algorithm_and_cluster.[N].algorithm
    string    算法
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "invalid_count": 0,
  "key_counts_by_algorithm": [
    {
      "algorithm": "SM4",
      "cluster_id": "0a5217b0bc064e42a7d2e3f3c49f2b81",
      "cluster_name": "otp",
      "invalid_count": 0,
      "server_type": "OTP",
      "tenant_id": "4740d5274ad740749a9686e1b7456a85",
      "total_count": 8,
      "valid_count": 8
    }
  ],
  "key_counts_by_algorithm_and_cluster": [
    {
      "algorithm": "SM4",
      "cluster_id": "0a5217b0bc064e42a7d2e3f3c49f2b81",
      "cluster_name": "otp",
      "invalid_count": 0,
      "server_type": "OTP",
      "tenant_id": "4740d5274ad740749a9686e1b7456a85",
      "total_count": 8,
      "valid_count": 8
    }
  ],
  "key_counts_by_service_type": [
    {
      "algorithm": "SM4",
      "cluster_id": "0a5217b0bc064e42a7d2e3f3c49f2b81",
      "cluster_name": "otp",
      "invalid_count": 0,
      "server_type": "OTP",
      "tenant_id": "4740d5274ad740749a9686e1b7456a85",
      "total_count": 8,
      "valid_count": 8
    }
  ],
  "total_count": 8,
  "valid_count": 8
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
