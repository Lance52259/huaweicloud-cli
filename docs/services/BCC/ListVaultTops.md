# ListVaultTops

查询使用最高的存储库，按使用容量或者按使用率排序返回

- 云服务：BCC（BCC）
- 接口版本：v1
- 请求方式：`GET /v1/{{domain_id}}/backup/vault-tops`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_id
    required    string    path    账号ID
  --metric_name
    required    string    query    返回的类型：按容量排序返回或者按使用率排序返回，取值范围：vault_util,used_vault_size
  --limit
    optional    integer    query    返回的存储库数量，取值范围(0,100]，默认值为5，用于限制结果数据条数。
  --region_id
    optional    string    query    区域ID
```

## 请求示例

1. 执行 `hcloud BCC ListVaultTops --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud BCC ListVaultTops --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "domain_id": "value"
  },
  "query": {
    "limit": 1,
    "metric_name": "value",
    "region_id": "value"
  }
}
```

```bash
hcloud BCC ListVaultTops --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    存储库总数
  vaults.[N].id
    string    存储库ID
  vaults.[N].time
    integer    指标时间，单位毫秒
  vaults.[N].dimension
    string    指标数据维度
  vaults.[N].value
    number    指标数据取值
  vaults.[N].unit
    string    指标数据的单位，例如：个、GB、%
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 3,
  "vaults": [
    {
      "dimension": "instance_id,f943ef69-1071-4a46-9c45-962c7f826da5",
      "time": 1746576000000,
      "unit": "%",
      "value": 50.37
    },
    {
      "dimension": "instance_id,0aae4cbc-f79c-4670-b178-bef948373197",
      "time": 1746576000000,
      "unit": "%",
      "value": 0
    },
    {
      "dimension": "instance_id,d2afb771-71e5-47a7-ba82-59d98ba24c0a",
      "time": 1746576000000,
      "unit": "%",
      "value": 0
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
