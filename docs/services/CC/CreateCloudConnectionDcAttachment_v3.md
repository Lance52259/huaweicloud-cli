# CreateCloudConnectionDcAttachment

创建云连接的专线网关连接。

- 云服务：CC（CC）
- 接口版本：v3
- 请求方式：`POST /v3/{{domain_id}}/ccaas/cloud-connection/{{cloud_connection_id}}/dc-attachments`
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
  --dc_attachment.cloud_connection_region_id
    required    string    body    云连接实例RegionID。
  --dc_attachment.cloud_connection_site_code
    required    string    body    云连接实例站点。
  --dc_attachment.dc_gateway_id
    required    string    body    专线网关的ID。
  --dc_attachment.dc_gateway_project_id
    required    string    body    专线网关的项目ID。
  --dc_attachment.dc_gateway_region_id
    required    string    body    RegionID。
  --dc_attachment.dc_gateway_site_code
    required    string    body    站点编码。
  --dc_attachment.dc_gateway_type
    required    string    body    专线网关的类型。gdgw：全球接入网关
  --dc_attachment.name
    required    string    body    实例名称。
  --dc_attachment.bandwidth_size
    optional    integer    body    带宽值，单位Mbps。
  --dc_attachment.description
    optional    string    body    实例描述。不支持 <>。
  --dc_attachment.global_connection_bandwidth_id
    optional    string    body    全域互联带宽ID。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CC CreateCloudConnectionDcAttachment/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CC CreateCloudConnectionDcAttachment/v3 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "dc_attachment": {
      "bandwidth_size": 20,
      "cloud_connection_region_id": "region-abc",
      "cloud_connection_site_code": "site-abc",
      "dc_gateway_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
      "dc_gateway_project_id": "32f7402e18154ce5861c9989df956394",
      "dc_gateway_region_id": "region-abc",
      "dc_gateway_site_code": "site-abc",
      "dc_gateway_type": "gdgw",
      "description": "description",
      "global_connection_bandwidth_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
      "name": "name"
    }
  },
  "path": {
    "cloud_connection_id": "b3983675-4c10-46b0-b451-ab2280b025d5",
    "domain_id": "f87a4b574ba18fbc43fcbdccdcdf48944caa"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CC CreateCloudConnectionDcAttachment/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 202）字段：

```text
  request_id
    string    请求ID。
  dc_attachment.id
    string    实例ID。
  dc_attachment.name
    string    实例名称。
  dc_attachment.description
    string    实例描述。不支持 <>。
  dc_attachment.domain_id
    string    实例所属账号ID。
  dc_attachment.created_at
    string    实例创建时间。UTC时间格式，yyyy-MM-ddTHH:mm:ss。
  dc_attachment.updated_at
    string    实例更新时间。UTC时间格式，yyyy-MM-ddTHH:mm:ss。
  dc_attachment.cloud_connection_id
    string    云连接实例ID。
  dc_attachment.cloud_connection_region_id
    string    云连接实例RegionID。
  dc_attachment.cloud_connection_site_code
    string    云连接实例站点。
  dc_attachment.dc_gateway_id
    string    专线网关的ID。
  dc_attachment.dc_gateway_type
    string    专线网关的类型。gdgw：全球接入网关
  dc_attachment.dc_gateway_project_id
    string    专线网关的项目ID。
  dc_attachment.dc_gateway_region_id
    string    RegionID。
  dc_attachment.dc_gateway_site_code
    string    站点编码。
  dc_attachment.dc_gateway_peer_link_id
    string    专线网关的连接ID。
  dc_attachment.global_connection_bandwidth_id
    string    全域互联带宽ID。
  dc_attachment.bandwidth_size
    integer    带宽值，单位Mbps。
  dc_attachment.state
    string    云连接连接状态。
    - AVAILABLE (可用)
    - CREATING (创建中)
    - UPDATING (更新中)
    - DELETING (删除中)
    - FAILED (失败)
    - DELETED (已删除)
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "dc_attachment": {
    "bandwidth_size": 20,
    "cloud_connection_id": "a3bad42033b84e269e9bbdf67aa8e72b",
    "cloud_connection_region_id": "cn-north-4",
    "cloud_connection_site_code": "cn-north-4",
    "created_at": "2024-06-05T07:08:09.479Z",
    "dc_gateway_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
    "dc_gateway_peer_link_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
    "dc_gateway_project_id": "32f7402e18154ce5861c9989df956394",
    "dc_gateway_region_id": "cn-north-4",
    "dc_gateway_site_code": "cn-north-bj4",
    "dc_gateway_type": "gdgw",
    "description": "description",
    "domain_id": "521bb3d98bed4c6c9ee8669bd0620f76",
    "global_connection_bandwidth_id": "a3bad42033b84e269e9bbdf67aa8e72b",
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
