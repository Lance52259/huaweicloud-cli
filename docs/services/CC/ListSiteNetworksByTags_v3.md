# ListSiteNetworksByTags

通过标签过滤分支网络实例。

- 云服务：CC（CC）
- 接口版本：v3
- 请求方式：`POST /v3/{{domain_id}}/dcaas/site-networks/filter`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_id
    required    string    path    账号ID。
  --tags.[N].key
    required    string    body    标签键，最大长度128个unicode字符，格式为大小写字母，数字，中划线“-”，下划线“_”，中文。
  --tags.[N].values.[N]
    required    array<string>    body    相同键的值列表
```

## 请求示例

1. 执行 `hcloud CC ListSiteNetworksByTags/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CC ListSiteNetworksByTags/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "tags": [
      {
        "key": "value",
        "values": [
          {}
        ]
      }
    ]
  },
  "path": {
    "domain_id": "value"
  }
}
```

```bash
hcloud CC ListSiteNetworksByTags/v3 --cli-profile=profileName --cli-jsonInput=request.json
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
  site_networks
    array    分支网络列表。
  site_networks.id
    string    -
  site_networks.name
    string    -
  site_networks.description
    string    实例描述。不支持 <>。
  site_networks.created_at
    string    实例创建时间。UTC时间格式，yyyy-MM-ddTHH:mm:ss。
  site_networks.updated_at
    string    实例更新时间。UTC时间格式，yyyy-MM-ddTHH:mm:ss。
  site_networks.domain_id
    string    -
  site_networks.state
    string    -
  site_networks.enterprise_project_id
    string    实例所属企业项目ID。
  site_networks.apply_policy_id
    string    应用策略ID。
  site_networks.tags
    array    实例标签。
  site_networks.tags.key
    string    -
  site_networks.tags.value
    string    -
  site_networks.topology
    string    -
  site_networks.connections
    array    分支连接列表。
  site_networks.connections.id
    string    -
  site_networks.connections.site_network_id
    string    分支网络ID。
  site_networks.connections.state
    string    -
  site_networks.connections.created_at
    string    实例创建时间。UTC时间格式，yyyy-MM-ddTHH:mm:ss。
  site_networks.connections.updated_at
    string    实例更新时间。UTC时间格式，yyyy-MM-ddTHH:mm:ss。
  site_networks.connections.edge_pair
    array    分支网络连接的两个端点定义，长度固定为2的数组。
  site_networks.connections.edge_pair.id
    string    -
  site_networks.connections.edge_pair.region_id
    string    -
  site_networks.connections.edge_pair.gateway_id
    string    网关的ID。
  site_networks.connections.edge_pair.gateway_type
    string    -
  site_networks.connections.edge_pair.site_code
    string    -
  site_networks.connections.edge_pair.project_id
    string    -
  site_networks.connections.cross_region_type
    string    -
  site_networks.connections.global_connection_bandwidth_id
    string    全域互联带宽ID。
  site_networks.connections.bandwidth_size
    string    -
  site_networks.connections.is_frozen
    boolean    是否冻结。
  site_networks.connections.frozen_effect
    string    -
  site_networks.connections.is_bind_bandwidth
    boolean    是否绑定带宽包。
  site_networks.hub_site
    string    -
  site_networks.hub_site.region_id
    string    -
  site_networks.hub_site.project_id
    string    -
  site_networks.hub_site.gateway_type
    string    -
  site_networks.hub_site.gateway_id
    string    网关的ID。
  site_networks.hub_site.site_code
    string    -
  site_networks.hub_site.asn
    integer    网络实例BGP协议的AS号。
  site_networks.sites
    array    点对点拓扑或者网状拓扑中的节点。
  site_networks.sites.region_id
    string    -
  site_networks.sites.project_id
    string    -
  site_networks.sites.gateway_type
    string    -
  site_networks.sites.gateway_id
    string    网关的ID。
  site_networks.sites.site_code
    string    -
  site_networks.sites.asn
    integer    网络实例BGP协议的AS号。
  site_networks.spoke_sites
    string    -
  site_networks.spoke_sites.region_id
    string    -
  site_networks.spoke_sites.project_id
    string    -
  site_networks.spoke_sites.gateway_type
    string    -
  site_networks.spoke_sites.gateway_id
    string    网关的ID。
  site_networks.spoke_sites.site_code
    string    -
  site_networks.spoke_sites.asn
    integer    网络实例BGP协议的AS号。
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
  "site_networks": [
    {
      "apply_policy_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
      "connections": [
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
      ],
      "created_at": "string",
      "description": "description",
      "domain_id": "521bb3d98bed4c6c9ee8669bd0620f76",
      "enterprise_project_id": "0c478f9e-73a4-4c45-b9bc-b2c3bfc0d4c0",
      "hub_site": {
        "asn": 64512,
        "gateway_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
        "gateway_type": "GDGW",
        "project_id": "32f7402e18154ce5861c9989df956394",
        "region_id": "region-abc",
        "site_code": "site-abc"
      },
      "id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
      "name": "name",
      "sites": [
        {
          "asn": 64512,
          "gateway_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
          "gateway_type": "GDGW",
          "project_id": "32f7402e18154ce5861c9989df956394",
          "region_id": "region-abc",
          "site_code": "site-abc"
        }
      ],
      "spoke_sites": [
        {
          "asn": 64512,
          "gateway_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
          "gateway_type": "GDGW",
          "project_id": "32f7402e18154ce5861c9989df956394",
          "region_id": "region-abc",
          "site_code": "site-abc"
        }
      ],
      "state": "AVAILABLE",
      "tags": [
        {
          "key": "key",
          "value": "value"
        }
      ],
      "topology": "mesh",
      "updated_at": "string"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
