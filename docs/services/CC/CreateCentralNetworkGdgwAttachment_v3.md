# CreateCentralNetworkGdgwAttachment

创建中心网络的GDGW附件。

- 云服务：CC（CC）
- 接口版本：v3
- 请求方式：`POST /v3/{{domain_id}}/gcn/central-network/{{central_network_id}}/gdgw-attachments`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --central_network_id
    required    string    path    中心网络的ID。
  --domain_id
    required    string    path    账号ID。
  --central_network_gdgw_attachment.enterprise_router_id
    required    string    body    企业路由器的ID。
  --central_network_gdgw_attachment.enterprise_router_project_id
    required    string    body    企业路由器的项目ID。
  --central_network_gdgw_attachment.enterprise_router_region_id
    required    string    body    ER路由器的regionID。
  --central_network_gdgw_attachment.global_dc_gateway_id
    required    string    body    Gdgw的ID。
  --central_network_gdgw_attachment.global_dc_gateway_project_id
    required    string    body    Gdgw的项目ID。
  --central_network_gdgw_attachment.global_dc_gateway_region_id
    required    string    body    Gdgw的RegionID。
  --central_network_gdgw_attachment.name
    required    string    body    实例名称。
  --central_network_gdgw_attachment.auto_associate_route_enabled
    optional    boolean    body    使能自动创建关联路由
  --central_network_gdgw_attachment.auto_propagate_route_enabled
    optional    boolean    body    使能自动创建传播路由
  --central_network_gdgw_attachment.central_network_plane_id
    optional    string    body    中心网络平面ID。
  --central_network_gdgw_attachment.description
    optional    string    body    实例描述。不支持 <>。
```

## 请求示例

1. 执行 `hcloud CC CreateCentralNetworkGdgwAttachment/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CC CreateCentralNetworkGdgwAttachment/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "central_network_gdgw_attachment": {
      "auto_associate_route_enabled": true,
      "auto_propagate_route_enabled": true,
      "central_network_plane_id": "value",
      "description": "value",
      "enterprise_router_id": "value",
      "enterprise_router_project_id": "value",
      "enterprise_router_region_id": "value",
      "global_dc_gateway_id": "value",
      "global_dc_gateway_project_id": "value",
      "global_dc_gateway_region_id": "value",
      "name": "value"
    }
  },
  "path": {
    "central_network_id": "value",
    "domain_id": "value"
  }
}
```

```bash
hcloud CC CreateCentralNetworkGdgwAttachment/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "central_network_gdgw_attachment": {
    "bandwidth_size": 20,
    "bandwidth_type": "BandwidthPackage",
    "central_network_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
    "central_network_plane_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
    "created_at": "2023-10-09T10:09:28.908Z",
    "description": "description",
    "domain_id": "XXX",
    "enterprise_router_attachment_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
    "enterprise_router_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
    "enterprise_router_project_id": "XXX",
    "enterprise_router_region_id": "region-abc",
    "enterprise_router_site_code": "site-abc",
    "global_connection_bandwidth_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
    "global_dc_gateway_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
    "global_dc_gateway_peer_link_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
    "global_dc_gateway_project_id": "XXX",
    "global_dc_gateway_region_id": "region-abc",
    "global_dc_gateway_site_code": "site-abc",
    "id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
    "is_frozen": false,
    "name": "name",
    "state": "AVAILABLE",
    "updated_at": "2023-10-09T10:09:28.908Z"
  },
  "request_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
