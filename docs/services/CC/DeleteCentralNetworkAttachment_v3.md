# DeleteCentralNetworkAttachment

删除中心网络附件。

- 云服务：CC（CC）
- 接口版本：v3
- 请求方式：`DELETE /v3/{{domain_id}}/gcn/central-network/{{central_network_id}}/attachments/{{attachment_id}}`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --attachment_id
    required    string    path    中心网络附件ID。
  --central_network_id
    required    string    path    中心网络的ID。
  --domain_id
    required    string    path    账号ID。
```

## 请求示例

```bash
hcloud CC DeleteCentralNetworkAttachment/v3 --cli-profile=profileName --attachment_id=value --central_network_id=value --domain_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 202）字段：

```text
  request_id
    string    请求ID。
  central_network_attachment.id
    string    实例ID。
  central_network_attachment.name
    string    实例名称。
  central_network_attachment.description
    string    实例描述。不支持 <>。
  central_network_attachment.domain_id
    string    实例所属账号ID。
  central_network_attachment.state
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
  central_network_attachment.created_at
    string    实例创建时间。UTC时间格式，yyyy-MM-ddTHH:mm:ss。
  central_network_attachment.updated_at
    string    实例更新时间。UTC时间格式，yyyy-MM-ddTHH:mm:ss。
  central_network_attachment.central_network_id
    string    中心网络ID。
  central_network_attachment.central_network_plane_id
    string    中心网络平面ID。
  central_network_attachment.global_connection_bandwidth_id
    string    全域互联带宽ID。
  central_network_attachment.bandwidth_type
    string    带宽类型包括：
    - BandwidthPackage (按带宽计费，需要绑定全域互联带宽，并指定分配带宽大小)
    - TestBandwidth (不收费的测试带宽，仅保留最小带宽，用于测试跨地域连通性）
  central_network_attachment.bandwidth_size
    integer    带宽值，单位Mbps。
  central_network_attachment.is_frozen
    boolean    是否冻结。
  central_network_attachment.enterprise_router_id
    string    企业路由器的ID。
  central_network_attachment.enterprise_router_project_id
    string    企业路由器的项目ID。
  central_network_attachment.enterprise_router_region_id
    string    ER路由器的regionID。
  central_network_attachment.enterprise_router_attachment_id
    string    企业路由器的连接ID。
  central_network_attachment.attachment_instance_type
    string    接入网络实例类型，GDGW (专线)和ER_ROUTE_TABLE (路由表)。
  central_network_attachment.attachment_instance_id
    string    中心网络附件对端实例ID，企业路由器的路由表ID或者GDGW的ID。
  central_network_attachment.attachment_id
    string    中心网络附件对端实例的连接ID，企业路由器的连接ID或者GDGW的连接ID。
  central_network_attachment.attachment_instance_project_id
    string    中心网络附件对端实例的项目ID。
  central_network_attachment.attachment_instance_region_id
    string    中心网络附件对端实例的regionID。
  central_network_attachment.attachment_instance_site_code
    string    中心网络附件对端实例的站点编码。
  central_network_attachment.enterprise_router_site_code
    string    中心网络企业路由器的站点编码。
  central_network_attachment.specification_value.auto_associate_route_enabled
    boolean    使能自动创建关联路由
  central_network_attachment.specification_value.auto_propagate_route_enabled
    boolean    使能自动创建传播路由
  central_network_attachment.specification_value.enterprise_router_table_id
    string    企业路由器的路由表ID。
  central_network_attachment.specification_value.attachment_parent_instance_id
    string    连接的父资源ID，这里表示企业路由器ID。
  central_network_attachment.specification_value.hosted_cloud
    string    - HWCloud (华为云)
    - Ireland (爱尔兰)
  central_network_attachment.specification_value.approved_state
    string    审批状态。
    - APPROVING (审批中)
    - APPROVED (已审批)
    - UNAPPROVED (审批未通过)
  central_network_attachment.specification_value.reason
    string    审批拒绝创建附件的原因。
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "central_network_attachment": {
    "attachment_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
    "attachment_instance_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
    "attachment_instance_project_id": "XXX",
    "attachment_instance_region_id": "region-abc",
    "attachment_instance_site_code": "site-abc",
    "attachment_instance_type": "GDGW",
    "bandwidth_size": 20,
    "bandwidth_type": "BandwidthPackage",
    "central_network_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
    "central_network_plane_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
    "created_at": "2023-10-09T10:15:32.134Z",
    "description": "description",
    "domain_id": "XXX",
    "enterprise_router_attachment_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
    "enterprise_router_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
    "enterprise_router_project_id": "XXX",
    "enterprise_router_region_id": "region-abc",
    "enterprise_router_site_code": "site-abc",
    "global_connection_bandwidth_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
    "id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
    "is_frozen": false,
    "name": "name",
    "specification_value": {
      "approved_state": "APPROVING",
      "attached_er_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
      "enterprise_router_table_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
      "hosted_cloud": "HWCloud",
      "reason": "string"
    },
    "state": "AVAILABLE",
    "updated_at": "2023-10-09T10:15:32.134Z"
  },
  "request_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
