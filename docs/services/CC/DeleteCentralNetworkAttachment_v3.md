# DeleteCentralNetworkAttachment

删除中心网络附件。

- 云服务：CC（CC）
- 接口版本：v3
- 请求方式：`DELETE /v3/{{domain_id}}/gcn/central-network/{{central_network_id}}/attachments/{{attachment_id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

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
