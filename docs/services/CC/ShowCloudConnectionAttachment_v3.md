# ShowCloudConnectionAttachment

查询云连接连接详情。

- 云服务：CC（CC）
- 接口版本：v3
- 请求方式：`GET /v3/{{domain_id}}/ccaas/cloud-connection/{{cloud_connection_id}}/attachments/{{id}}`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --cloud_connection_id
    required    string    path    云连接的ID。
  --domain_id
    required    string    path    账号ID。
  --id
    required    string    path    实例ID。
```

## 请求示例

```bash
hcloud CC ShowCloudConnectionAttachment/v3 --cli-profile=profileName --cloud_connection_id=value --domain_id=value --id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_id
    string    请求ID。
  attachment.id
    string    实例ID。
  attachment.name
    string    实例名称。
  attachment.description
    string    实例描述。不支持 <>。
  attachment.domain_id
    string    实例所属账号ID。
  attachment.created_at
    string    实例创建时间。UTC时间格式，yyyy-MM-ddTHH:mm:ss。
  attachment.updated_at
    string    实例更新时间。UTC时间格式，yyyy-MM-ddTHH:mm:ss。
  attachment.cloud_connection_id
    string    云连接实例ID。
  attachment.cloud_connection_region_id
    string    云连接实例RegionID。
  attachment.cloud_connection_site_code
    string    云连接实例站点。
  attachment.attachment_instance_id
    string    云连接连接对端实例ID。
  attachment.attachment_instance_type
    string    云连接连接的资源类型。
    vpc: VPC。
    vpn: VPN。
    dc_gateway: 专线网关。
  attachment.attachment_instance_sub_resource_id
    string    云连接连接对端实例子资源ID。
  attachment.attachment_instance_project_id
    string    云连接连接对端实例的项目ID。
  attachment.attachment_instance_region_id
    string    云连接连接对端实例的regionID。
  attachment.attachment_instance_site_code
    string    云连接连接对端实例的站点编码。
  attachment.state
    string    云连接连接状态。
    - AVAILABLE (可用)
    - CREATING (创建中)
    - UPDATING (更新中)
    - DELETING (删除中)
    - FAILED (失败)
    - DELETED (已删除)
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "attachment": {
    "attachment_instance_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
    "attachment_instance_project_id": "32f7402e18154ce5861c9989df956394",
    "attachment_instance_region_id": "cn-north-4",
    "attachment_instance_site_code": "cn-north-4",
    "attachment_instance_type": "vpc",
    "cloud_connection_id": "a3bad42033b84e269e9bbdf67aa8e72b",
    "cloud_connection_region_id": "cn-north-4",
    "cloud_connection_site_code": "cn-north-4",
    "created_at": "2024-06-05T07:08:09.479Z",
    "description": "description",
    "domain_id": "521bb3d98bed4c6c9ee8669bd0620f76",
    "id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
    "name": "name",
    "state": "AVAILABLE",
    "updated_at": "2024-06-05T07:08:09.479Z"
  },
  "request_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
