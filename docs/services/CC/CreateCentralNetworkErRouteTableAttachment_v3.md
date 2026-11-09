# CreateCentralNetworkErRouteTableAttachment

创建中心网络的路由表附件。

- 云服务：CC（CC）
- 接口版本：v3
- 请求方式：`POST /v3/{{domain_id}}/gcn/central-network/{{central_network_id}}/er-route-table-attachments`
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
  --central_network_er_route_table_attachment.attached_er_id
    required    string    body    被挂载的企业路由器ID。
  --central_network_er_route_table_attachment.attached_er_table_id
    required    string    body    被挂载的企业路由器的路由表ID。
  --central_network_er_route_table_attachment.attached_er_table_project_id
    required    string    body    被挂载的企业路由器的项目ID。
  --central_network_er_route_table_attachment.attached_er_table_region_id
    required    string    body    ER路由器的regionID。
  --central_network_er_route_table_attachment.central_network_plane_id
    required    string    body    中心网络平面ID。
  --central_network_er_route_table_attachment.enterprise_router_id
    required    string    body    企业路由器的ID。
  --central_network_er_route_table_attachment.enterprise_router_project_id
    required    string    body    企业路由器的项目ID。
  --central_network_er_route_table_attachment.enterprise_router_region_id
    required    string    body    ER路由器的regionID。
  --central_network_er_route_table_attachment.enterprise_router_table_id
    required    string    body    企业路由器的路由表ID。
  --central_network_er_route_table_attachment.hosted_cloud
    required    string    body    - HWCloud (华为云)
    - Ireland (爱尔兰)
  --central_network_er_route_table_attachment.name
    required    string    body    实例名称。
  --central_network_er_route_table_attachment.attachment_id
    optional    string    body    中心网络附件对端实例的连接ID，企业路由器的连接ID或者GDGW的连接ID。
  --central_network_er_route_table_attachment.auto_associate_route_enabled
    optional    boolean    body    使能自动创建关联路由
  --central_network_er_route_table_attachment.auto_propagate_route_enabled
    optional    boolean    body    使能自动创建传播路由
  --central_network_er_route_table_attachment.description
    optional    string    body    实例描述。不支持 <>。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CC CreateCentralNetworkErRouteTableAttachment/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CC CreateCentralNetworkErRouteTableAttachment/v3 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "central_network_er_route_table_attachment": {
      "attached_er_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
      "attached_er_table_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
      "attached_er_table_project_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
      "attached_er_table_region_id": "region-abc",
      "attachment_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
      "auto_associate_route_enabled": true,
      "auto_propagate_route_enabled": true,
      "central_network_plane_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
      "description": "description",
      "enterprise_router_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
      "enterprise_router_project_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
      "enterprise_router_region_id": "region-abc",
      "enterprise_router_table_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
      "hosted_cloud": "HWCloud",
      "name": "name"
    }
  },
  "path": {
    "central_network_id": "b3983675-4c10-46b0-b451-ab2280b025d5",
    "domain_id": "f87a4b574ba18fbc43fcbdccdcdf48944caa"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CC CreateCentralNetworkErRouteTableAttachment/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 202）字段：

```text
  request_id
    string    请求ID。
  central_network_er_route_table_attachment.id
    string    实例ID。
  central_network_er_route_table_attachment.name
    string    实例名称。
  central_network_er_route_table_attachment.description
    string    实例描述。不支持 <>。
  central_network_er_route_table_attachment.domain_id
    string    实例所属账号ID。
  central_network_er_route_table_attachment.state
    string    中心网络连接状态。
    - AVAILABLE (可用)
    - CREATING (创建中)
    - UPDATING (更新中)
    - DELETING (删除中)
    - FREEZING (冻结中)
    - UNFREEZING (解冻中)
    - RECOVERING (恢复中)
    - FAILED (失败)
    - DELETED (已删除)
    - APPROVING (审批中)
    - APPROVED (已审批)
    - UNAPPROVED (审批未通过)
  central_network_er_route_table_attachment.created_at
    string    实例创建时间。UTC时间格式，yyyy-MM-ddTHH:mm:ss。
  central_network_er_route_table_attachment.updated_at
    string    实例更新时间。UTC时间格式，yyyy-MM-ddTHH:mm:ss。
  central_network_er_route_table_attachment.central_network_id
    string    中心网络ID。
  central_network_er_route_table_attachment.central_network_plane_id
    string    中心网络平面ID。
  central_network_er_route_table_attachment.global_connection_bandwidth_id
    string    全域互联带宽ID。
  central_network_er_route_table_attachment.is_frozen
    boolean    是否冻结。
  central_network_er_route_table_attachment.bandwidth_type
    string    带宽类型包括：
    - BandwidthPackage (按带宽计费，需要绑定全域互联带宽，并指定分配带宽大小)
    - TestBandwidth (不收费的测试带宽，仅保留最小带宽，用于测试跨地域连通性）
  central_network_er_route_table_attachment.bandwidth_size
    integer    带宽值，单位Mbps。
  central_network_er_route_table_attachment.enterprise_router_id
    string    企业路由器的ID。
  central_network_er_route_table_attachment.enterprise_router_project_id
    string    企业路由器的项目ID。
  central_network_er_route_table_attachment.enterprise_router_region_id
    string    ER路由器的regionID。
  central_network_er_route_table_attachment.enterprise_router_attachment_id
    string    企业路由器的连接ID。
  central_network_er_route_table_attachment.auto_associate_route_enabled
    boolean    使能自动创建关联路由
  central_network_er_route_table_attachment.auto_propagate_route_enabled
    boolean    使能自动创建传播路由
  central_network_er_route_table_attachment.enterprise_router_table_id
    string    企业路由器的路由表ID。
  central_network_er_route_table_attachment.enterprise_router_site_code
    string    中心网络企业路由器的站点编码。
  central_network_er_route_table_attachment.attached_er_table_project_id
    string    被挂载的企业路由器的项目ID。
  central_network_er_route_table_attachment.attached_er_table_region_id
    string    ER路由器的regionID。
  central_network_er_route_table_attachment.attached_er_id
    string    被挂载的企业路由器ID。
  central_network_er_route_table_attachment.attached_er_table_id
    string    被挂载的企业路由器的路由表ID。
  central_network_er_route_table_attachment.attached_er_attachment_id
    string    被挂载的企业路由器的连接ID。
  central_network_er_route_table_attachment.attached_er_table_site_code
    string    被挂载的企业路由器的站点编码。
  central_network_er_route_table_attachment.hosted_cloud
    string    - HWCloud (华为云)
    - Ireland (爱尔兰)
  central_network_er_route_table_attachment.approved_state
    string    审批状态。
    - APPROVING (审批中)
    - APPROVED (已审批)
    - UNAPPROVED (审批未通过)
  central_network_er_route_table_attachment.reason
    string    审批拒绝创建企业路由表附件的原因。
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "central_network_er_route_table_attachment": {
    "approved_state": "APPROVING",
    "attached_er_attachment_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
    "attached_er_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
    "attached_er_table_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
    "attached_er_table_project_id": "XXX",
    "attached_er_table_region_id": "region-abc",
    "attached_er_table_site_code": "site-abc",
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
    "enterprise_router_table_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
    "global_connection_bandwidth_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
    "hosted_cloud": "HWCloud",
    "id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
    "is_frozen": false,
    "name": "name",
    "reason": "APPROVING",
    "state": "AVAILABLE",
    "updated_at": "2023-10-09T10:09:28.908Z"
  },
  "request_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
