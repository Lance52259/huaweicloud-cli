# CreateCloudConnectionErAttachment

创建云连接的企业路由器连接。

- 云服务：CC（CC）
- 接口版本：v3
- 请求方式：`POST /v3/{{domain_id}}/ccaas/cloud-connection/{{cloud_connection_id}}/er-attachments`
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
  --er_attachment.cloud_connection_region_id
    required    string    body    云连接实例RegionID。
  --er_attachment.cloud_connection_site_code
    required    string    body    云连接实例站点。
  --er_attachment.er_id
    required    string    body    ER实例的ID。
  --er_attachment.er_project_id
    required    string    body    ER的项目ID。
  --er_attachment.er_region_id
    required    string    body    ER的regionID。
  --er_attachment.er_site_code
    required    string    body    ER的站点编码。
  --er_attachment.name
    required    string    body    实例名称。
  --er_attachment.bandwidth_size
    optional    integer    body    带宽值，单位Mbps。
  --er_attachment.description
    optional    string    body    实例描述。不支持 <>。
  --er_attachment.er_route_table_id
    optional    string    body    ER路由表的ID。
  --er_attachment.global_connection_bandwidth_id
    optional    string    body    全域互联带宽ID。
```

## 请求示例

1. 执行 `hcloud CC CreateCloudConnectionErAttachment/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CC CreateCloudConnectionErAttachment/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "er_attachment": {
      "bandwidth_size": 1,
      "cloud_connection_region_id": "value",
      "cloud_connection_site_code": "value",
      "description": "value",
      "er_id": "value",
      "er_project_id": "value",
      "er_region_id": "value",
      "er_route_table_id": "value",
      "er_site_code": "value",
      "global_connection_bandwidth_id": "value",
      "name": "value"
    }
  },
  "path": {
    "cloud_connection_id": "value",
    "domain_id": "value"
  }
}
```

```bash
hcloud CC CreateCloudConnectionErAttachment/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "er_attachment": {
    "bandwidth_size": 20,
    "cloud_connection_id": "a3bad42033b84e269e9bbdf67aa8e72b",
    "cloud_connection_region_id": "cn-north-4",
    "cloud_connection_site_code": "cn-north-4",
    "created_at": "2024-06-05T07:08:09.479Z",
    "description": "description",
    "domain_id": "521bb3d98bed4c6c9ee8669bd0620f76",
    "er_attachment_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
    "er_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
    "er_project_id": "32f7402e18154ce5861c9989df956394",
    "er_region_id": "cn-north-4",
    "er_route_table_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
    "er_site_code": "cn-north-bj4",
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
