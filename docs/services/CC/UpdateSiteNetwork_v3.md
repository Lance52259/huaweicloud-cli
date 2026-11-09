# UpdateSiteNetwork

更新分支网络详情。

- 云服务：CC（CC）
- 接口版本：v3
- 请求方式：`PUT /v3/{{domain_id}}/dcaas/site-networks/{{site_network_id}}`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --domain_id
    required    string    path    账号ID。
  --site_network_id
    required    string    path    分支网络的ID。
  --site_network.description
    optional    string    body    实例描述。不支持 <>。
  --site_network.name
    optional    string    body    实例名称。
  --site_network.tags.[N].key
    optional    string    body    标签键，最大长度128个unicode字符，格式为大小写字母，数字，中划线“-”，下划线“_”，中文。
  --site_network.tags.[N].value
    optional    string    body    标签值，最大长度255个unicode字符，格式为大小写字母，数字，中划线“-”，下划线“_”，点“.”，中文。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CC UpdateSiteNetwork/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CC UpdateSiteNetwork/v3 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "site_network": {
      "description": "description",
      "name": "name",
      "tags": [
        {
          "key": "key",
          "value": "value"
        }
      ]
    }
  },
  "path": {
    "domain_id": "f87a4b574ba18fbc43fcbdccdcdf48944caa",
    "site_network_id": "b3983675-4c10-46b0-b451-ab2280b025d5"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CC UpdateSiteNetwork/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_id
    string    请求ID。
  site_network.id
    string    实例ID。
  site_network.name
    string    实例名称。
  site_network.description
    string    实例描述。不支持 <>。
  site_network.created_at
    string    实例创建时间。UTC时间格式，yyyy-MM-ddTHH:mm:ss。
  site_network.updated_at
    string    实例更新时间。UTC时间格式，yyyy-MM-ddTHH:mm:ss。
  site_network.domain_id
    string    实例所属账号ID。
  site_network.state
    string    分支网络状态。
    - AVAILABLE (可用)
    - UPDATING (处理中)
    - FAILED (失败)
    - CREATING (创建中
    - DELETING (删除中)
    - DELETED (已删除)
    - NON-COMPLETE (配置未完成)
    - RESTORING (恢复中)
  site_network.enterprise_project_id
    string    实例所属企业项目ID。
  site_network.apply_policy_id
    string    应用策略ID。
  site_network.tags.[N].key
    string    标签键，最大长度128个unicode字符，格式为大小写字母，数字，中划线“-”，下划线“_”，中文。
  site_network.tags.[N].value
    string    标签值，最大长度255个unicode字符，格式为大小写字母，数字，中划线“-”，下划线“_”，点“.”，中文。
  site_network.topology
    string    拓扑结构。
    - p2p（点对点拓扑）
    - mesh （网状拓扑）
    - star （星形拓扑）
    - hybrid （混合拓扑）
  site_network.connections.[N]
    array<string>    分支连接。
  site_network.sites.[N]
    array<string>    分支信息。
  site_network.hub_site.region_id
    string    RegionID。
  site_network.hub_site.project_id
    string    实例所属项目ID。
  site_network.hub_site.gateway_type
    string    网关的类型。GDGW：全球接入网关。
  site_network.hub_site.gateway_id
    string    网关的ID。
  site_network.hub_site.site_code
    string    站点编码。
  site_network.hub_site.asn
    integer    网络实例BGP协议的AS号。
  site_network.spoke_sites.[N]
    array<string>    分支信息。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "request_id": "0050ea65af7e190d9a791d9e69f28e63",
  "site_network": {
    "apply_policy_id": "43ad756e-2780-463e-a8ed-27a5bd77b7a7",
    "connections": [
      {
        "bandwidth_size": 20,
        "cross_region_type": "inter-region",
        "edge_pair": [
          {
            "gateway_id": "8641d7f0-bd0c-49fe-8b70-3649cd7dd9b1",
            "gateway_type": "GDGW",
            "id": "1c233723-234c-4b50-8fba-7072b4c6aa1a",
            "project_id": "XXX",
            "region_id": "region-abc",
            "site_code": "region-abc"
          },
          {
            "gateway_id": "8641d7f0-bd0c-49fe-8b70-3649cd7dd9b1",
            "gateway_type": "GDGW",
            "id": "1c233723-234c-4b50-8fba-7072b4c6aa11",
            "project_id": "XXX",
            "region_id": "region-abc",
            "site_code": "region-abc"
          }
        ],
        "global_connection_bandwidth_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
        "id": "1c233723-234c-4b50-8fba-7072b4c6aa1a",
        "is_bind_bandwidth": false,
        "is_frozen": false,
        "state": "AVAILABLE"
      }
    ],
    "created_at": "2023-10-09T10:15:32.134Z",
    "domain_id": "XXX",
    "enterprise_project_id": "0",
    "id": "eb350a5c-06c1-4b12-9ae4-3820f31faaa0",
    "name": "er-connection",
    "sites": [
      {
        "gateway_id": "1c233723-234c-4b50-8fba-7072b4c6aa1a",
        "gateway_type": "GDGW",
        "project_id": "XXX",
        "region_id": "region-abc",
        "site_code": "region-abc"
      },
      {
        "gateway_id": "8641d7f0-bd0c-49fe-8b70-3649cd7dd9b1",
        "gateway_type": "GDGW",
        "project_id": "XXX",
        "region_id": "region-abc",
        "site_code": "region-abc"
      }
    ],
    "state": "AVAILABLE",
    "topology": "p2p",
    "updated_at": "2023-10-09T10:15:32.134Z"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
