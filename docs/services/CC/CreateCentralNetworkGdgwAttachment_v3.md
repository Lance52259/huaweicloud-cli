# CreateCentralNetworkGdgwAttachment

创建中心网络的GDGW附件。

- 云服务：CC（CC）
- 接口版本：v3
- 请求方式：`POST /v3/{{domain_id}}/gcn/central-network/{{central_network_id}}/gdgw-attachments`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --central_network_id
    required    string    path    中心网络的ID。
  --domain_id
    required    string    path    账号ID。
  --central_network_gdgw_attachment
    required    object    body    -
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

1. **获取操作参数JSON骨架**

执行 `hcloud CC CreateCentralNetworkGdgwAttachment/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CC CreateCentralNetworkGdgwAttachment/v3 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CC CreateCentralNetworkGdgwAttachment/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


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
