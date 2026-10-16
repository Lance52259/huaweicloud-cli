# ShowStoragePool

查询存储池详情。

- 云服务：CloudPond（CloudPond）
- 接口版本：v1
- 请求方式：`GET /v1/{{domain_id}}/storage-pools/{{id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_id
    required    string    path    path中租户的账号ID
  --id
    required    string    path    存储池ID
```

## 请求示例

```bash
hcloud CloudPond ShowStoragePool/v1 --cli-profile=profileName --domain_id=value --id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "storage_pool": {
    "assigned_size": 36,
    "capacity": 144,
    "created_at": "2022-01-18T02:56:02.76091Z",
    "edge_site_id": "a4a36874-c41b-4295-9fd5-6823864fd564",
    "effected_at": "2022-01-19T02:59:25Z",
    "id": "d70a8f73-edef-4b71-beb3-7dbc22f0365e",
    "market_options": {
      "charge_mode": "prepaid",
      "prepaid_options": {
        "order_id": "CS2201181056V3SK6",
        "pay_mode": "FULL",
        "product_id": "OFFI644832402269233154"
      }
    },
    "name": "SAS-ojoiv",
    "resource_spec_code": "ies.blockstorage.gear1",
    "status": "AVAILABLE",
    "storage_type": "SAS",
    "updated_at": "2022-01-18T02:59:56.5601Z"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
