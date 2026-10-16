# ListStoragePools

查询存储池列表。

- 云服务：CloudPond（CloudPond）
- 接口版本：v2
- 请求方式：`GET /v2/{{domain_id}}/storage-pools`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_id
    required    string    path    path中租户的账号ID
  --edge_site_id
    optional    string    query    边缘小站ID
  --limit
    optional    integer    query    每页的数量
  --marker
    optional    string    query    分页标识
  --status.[N]
    optional    array<string>    query    根据存储池状态查询，支持多值查询
```

## 请求示例

1. 执行 `hcloud CloudPond ListStoragePools/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CloudPond ListStoragePools/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "domain_id": "value"
  },
  "query": {
    "edge_site_id": "value",
    "limit": 1,
    "marker": "value",
    "status.[N]": [
      "value1"
    ]
  }
}
```

```bash
hcloud CloudPond ListStoragePools/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "page_info": {
    "current_count": 1
  },
  "storage_pools": [
    {
      "assigned_size": 36,
      "capacity": 144,
      "edge_site_id": "a4a36874-c41b-4295-9fd5-6823864fd564",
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
      "product_info": {
        "cloud_service_type": "hws.service.type.ies",
        "resource_spec_code": "ies.blockstorage.gear1",
        "resource_type": "hws.resource.type.iesvolume"
      },
      "status": "AVAILABLE",
      "storage_type": "SAS"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
