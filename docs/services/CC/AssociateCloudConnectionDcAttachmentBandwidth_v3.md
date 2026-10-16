# AssociateCloudConnectionDcAttachmentBandwidth

关联云连接的专线网关连接带宽。

- 云服务：CC（CC）
- 接口版本：v3
- 请求方式：`POST /v3/{{domain_id}}/ccaas/cloud-connection/{{cloud_connection_id}}/dc-attachments/{{id}}/associate`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --cloud_connection_id
    required    string    path    云连接的ID。
  --domain_id
    required    string    path    账号ID。
  --id
    required    string    path    实例ID。
  --dc_attachment.bandwidth_size
    optional    integer    body    带宽值，单位Mbps。
  --dc_attachment.global_connection_bandwidth_id
    optional    string    body    全域互联带宽ID。
```

## 请求示例

1. 执行 `hcloud CC AssociateCloudConnectionDcAttachmentBandwidth/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CC AssociateCloudConnectionDcAttachmentBandwidth/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "dc_attachment": {
      "bandwidth_size": 1,
      "global_connection_bandwidth_id": "value"
    }
  },
  "path": {
    "cloud_connection_id": "value",
    "domain_id": "value",
    "id": "value"
  }
}
```

```bash
hcloud CC AssociateCloudConnectionDcAttachmentBandwidth/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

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
