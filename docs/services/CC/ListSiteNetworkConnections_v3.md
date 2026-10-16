# ListSiteNetworkConnections

查询分支网络连接列表。

- 云服务：CC（CC）
- 接口版本：v3
- 请求方式：`GET /v3/{{domain_id}}/dcaas/site-network/{{site_network_id}}/connections`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_id
    required    string    path    账号ID。
  --site_network_id
    required    string    path    分支网络的ID。
```

## 请求示例

```bash
hcloud CC ListSiteNetworkConnections/v3 --cli-profile=profileName --domain_id=value --site_network_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_id
    string    请求ID。
  page_info
    string    -
  page_info.next_marker
    string    向后分页标识符。
  page_info.previous_marker
    string    向前分页标识符。
  page_info.current_count
    integer    当前列表中资源数量。
  site_connection
    array    分支网络连接列表。
  site_connection.id
    string    -
  site_connection.site_network_id
    string    分支网络ID。
  site_connection.state
    string    -
  site_connection.created_at
    string    实例创建时间。UTC时间格式，yyyy-MM-ddTHH:mm:ss。
  site_connection.updated_at
    string    实例更新时间。UTC时间格式，yyyy-MM-ddTHH:mm:ss。
  site_connection.edge_pair
    array    分支网络连接的两个端点定义，长度固定为2的数组。
  site_connection.edge_pair.id
    string    -
  site_connection.edge_pair.region_id
    string    -
  site_connection.edge_pair.gateway_id
    string    网关的ID。
  site_connection.edge_pair.gateway_type
    string    -
  site_connection.edge_pair.site_code
    string    -
  site_connection.edge_pair.project_id
    string    -
  site_connection.cross_region_type
    string    -
  site_connection.global_connection_bandwidth_id
    string    全域互联带宽ID。
  site_connection.bandwidth_size
    string    -
  site_connection.is_frozen
    boolean    是否冻结。
  site_connection.frozen_effect
    string    -
  site_connection.is_bind_bandwidth
    boolean    是否绑定带宽包。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "page_info": {
    "current_count": 1,
    "next_marker": "8EDF12u71N...",
    "previous_marker": "8EDF12u71N..."
  },
  "request_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
  "site_connection": [
    {
      "bandwidth_size": 20,
      "created_at": "string",
      "cross_region_type": "intra-region",
      "edge_pair": [
        {
          "gateway_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
          "gateway_type": "GDGW",
          "id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
          "project_id": "32f7402e18154ce5861c9989df956394",
          "region_id": "region-abc",
          "site_code": "site-abc"
        }
      ],
      "frozen_effect": "RELEASABLE",
      "global_connection_bandwidth_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
      "id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
      "is_bind_bandwidth": false,
      "is_frozen": false,
      "site_network_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
      "state": "AVAILABLE",
      "updated_at": "string"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
