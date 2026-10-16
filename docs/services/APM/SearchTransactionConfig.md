# SearchTransactionConfig

查询已配置好的URL跟踪配置列表。

- 云服务：APM（APM）
- 接口版本：v1
- 请求方式：`POST /v1/apm2/openapi/transaction/transaction-config-search`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --x-business-id
    required    integer    header    应用id。
  --business_id
    required    integer    body    应用id。
  --page_no
    required    integer    body    页码。
  --page_size
    required    integer    body    每页数量。
  --env_id
    optional    integer    body    环境id。
```

## 请求示例

1. 执行 `hcloud APM SearchTransactionConfig --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud APM SearchTransactionConfig --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "business_id": 1,
    "env_id": 1,
    "page_no": 1,
    "page_size": 1
  }
}
```

```bash
hcloud APM SearchTransactionConfig --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  transaction_config_item_list.[N].id
    integer    配置id。
  transaction_config_item_list.[N].business_id
    integer    应用id。
  transaction_config_item_list.[N].env_id
    integer    环境id。
  transaction_config_item_list.[N].method
    string    请求方式。
  transaction_config_item_list.[N].env_name
    string    环境名称。
  transaction_config_item_list.[N].region
    string    region显示英文名称。
  transaction_config_item_list.[N].type
    string    类型。
  transaction_config_item_list.[N].app_name
    string    应用名称。
  transaction_config_item_list.[N].url
    string    url地址。
  total_page
    integer    总页数。
  total_count
    integer    总配置数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "total_count": 11,
  "total_page": 2,
  "transaction_config_item_list": [
    {
      "app_name": "lubanops-web",
      "business_id": 6,
      "env_id": 52,
      "env_name": "cn-east-204",
      "id": 36,
      "method": "GET",
      "region": "cn-east-204",
      "type": "Url",
      "url": "/apm2/web/cmdb/business/v1/get-business-detail/{business_id}"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
