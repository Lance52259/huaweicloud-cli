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
      "bandwidth_size": 20,
      "global_connection_bandwidth_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b"
    }
  },
  "path": {
    "domain_id": "f87a4b574ba18fbc43fcbdccdcdf48944caa",
    "site_connection_id": "value",
    "site_network_id": "b3983675-4c10-46b0-b451-ab2280b025d5"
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

成功响应（HTTP 202）字段：

```text
  request_id
    string    请求ID。
  site_connection.id
    string    实例ID。
  site_connection.site_network_id
    string    分支网络ID。
  site_connection.state
    string    分支网络连接状态。
    - AVAILABLE （可用）
    - CREATING （创建中）
    - UPDATING （更新中）
    - DELETING （删除中）
    - FREEZING （冻结中）
    - UNFREEZING （解冻中）
    - RECOVERING （恢复中）
    - FAILED （失败）
    - FREEZED （冻结）
    - DELETED （已删除）
  site_connection.created_at
    string    实例创建时间。UTC时间格式，yyyy-MM-ddTHH:mm:ss。
  site_connection.updated_at
    string    实例更新时间。UTC时间格式，yyyy-MM-ddTHH:mm:ss。
  site_connection.edge_pair.[N]
    array<string>    分支网络连接的两个端点定义，长度固定为2的数组。
  site_connection.cross_region_type
    string    跨地域类型。
    - intra-region （同地域）
    - inter-region （跨地域）
  site_connection.global_connection_bandwidth_id
    string    全域互联带宽ID。
  site_connection.bandwidth_size
    integer    带宽值，单位Mbps。
  site_connection.is_frozen
    boolean    是否冻结。
  site_connection.frozen_effect
    string    冻结效果。
    - RELEASABLE（冻结可释放）
    - UNRELEASABLE（冻结不可释放）
  site_connection.is_bind_bandwidth
    boolean    是否绑定带宽包。
```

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
