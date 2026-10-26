# AssociateSiteNetworkBandwidth

关联分支连接带宽。

- 云服务：CC（CC）
- 接口版本：v3
- 请求方式：`POST /v3/{{domain_id}}/dcaas/site-network/{{site_network_id}}/connections/{{site_connection_id}}/associate`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --domain_id
    required    string    path    账号ID。
  --site_connection_id
    required    string    path    分支连接的ID
  --site_network_id
    required    string    path    分支网络的ID。
  --site_connection
    required    object    body    -
  --site_connection.bandwidth_size
    optional    integer    body    带宽值，单位Mbps。
  --site_connection.global_connection_bandwidth_id
    optional    string    body    全域互联带宽ID。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CC AssociateSiteNetworkBandwidth/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CC AssociateSiteNetworkBandwidth/v3 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CC AssociateSiteNetworkBandwidth/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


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
