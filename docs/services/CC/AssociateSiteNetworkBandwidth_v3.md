# AssociateSiteNetworkBandwidth

关联分支连接带宽。

- 云服务：CC（CC）
- 接口版本：v3
- 请求方式：`POST /v3/{{domain_id}}/dcaas/site-network/{{site_network_id}}/connections/{{site_connection_id}}/associate`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_id
    required    string    path    账号ID。
  --site_connection_id
    required    string    path    分支连接的ID
  --site_network_id
    required    string    path    分支网络的ID。
  --site_connection.bandwidth_size
    optional    integer    body    带宽值，单位Mbps。
  --site_connection.global_connection_bandwidth_id
    optional    string    body    全域互联带宽ID。
```

## 请求示例

1. 执行 `hcloud CC AssociateSiteNetworkBandwidth/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CC AssociateSiteNetworkBandwidth/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "site_connection": {
      "bandwidth_size": 1,
      "global_connection_bandwidth_id": "value"
    }
  },
  "path": {
    "domain_id": "value",
    "site_connection_id": "value",
    "site_network_id": "value"
  }
}
```

```bash
hcloud CC AssociateSiteNetworkBandwidth/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "request_id": "0050ea65af7e190d9a791d9e69f28e63",
  "site_connection": {
    "bandwidth_size": 0,
    "created_at": "2023-10-09T10:15:32.134Z",
    "cross_region_type": "inter-region",
    "edge_pair": [
      {
        "gateway_id": "1c233723-234c-4b50-8fba-7072b4c6aa1a",
        "gateway_type": "GDGW",
        "id": "1c233723-234c-4b50-8fba-7072b4c6aa1a",
        "project_id": "XXX",
        "region_id": "region-abc",
        "site_code": "region-abc"
      },
      {
        "gateway_id": "8641d7f0-bd0c-49fe-8b70-3649cd7dd9b2",
        "gateway_type": "GDGW",
        "id": "1c233723-234c-4b50-8fba-7072b4c6aa11",
        "project_id": "XXX",
        "region_id": "region-abc",
        "site_code": "region-abc"
      }
    ],
    "id": "eb350a5c-06c1-4b12-9ae4-3820f31faaa0",
    "is_frozen": false,
    "site_network_id": "eb350a5c-06c1-4b12-9ae4-3820f31faaa0",
    "state": "UPDATING",
    "updated_at": "2023-10-09T10:15:32.134Z"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
