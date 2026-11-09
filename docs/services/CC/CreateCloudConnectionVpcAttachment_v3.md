# CreateCloudConnectionVpcAttachment

创建云连接的VPC连接。

- 云服务：CC（CC）
- 接口版本：v3
- 请求方式：`POST /v3/{{domain_id}}/ccaas/cloud-connection/{{cloud_connection_id}}/vpc-attachments`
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
  --vpc_attachment.cloud_connection_region_id
    required    string    body    云连接实例RegionID。
  --vpc_attachment.cloud_connection_site_code
    required    string    body    云连接实例站点。
  --vpc_attachment.name
    required    string    body    实例名称。
  --vpc_attachment.vpc_id
    required    string    body    VPC的ID。
  --vpc_attachment.vpc_project_id
    required    string    body    VPC的项目ID。
  --vpc_attachment.vpc_virsubnet_id
    required    string    body    VPC子网的ID。
  --vpc_attachment.description
    optional    string    body    实例描述。不支持 <>。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CC CreateCloudConnectionVpcAttachment/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CC CreateCloudConnectionVpcAttachment/v3 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "vpc_attachment": {
      "cloud_connection_region_id": "region-abc",
      "cloud_connection_site_code": "site-abc",
      "description": "description",
      "name": "name",
      "vpc_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
      "vpc_project_id": "32f7402e18154ce5861c9989df956394",
      "vpc_virsubnet_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b"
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
hcloud CC CreateCloudConnectionVpcAttachment/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 202）字段：

```text
  request_id
    string    请求ID。
  vpc_attachment.id
    string    实例ID。
  vpc_attachment.name
    string    实例名称。
  vpc_attachment.description
    string    实例描述。不支持 <>。
  vpc_attachment.domain_id
    string    实例所属账号ID。
  vpc_attachment.created_at
    string    实例创建时间。UTC时间格式，yyyy-MM-ddTHH:mm:ss。
  vpc_attachment.updated_at
    string    实例更新时间。UTC时间格式，yyyy-MM-ddTHH:mm:ss。
  vpc_attachment.cloud_connection_id
    string    云连接实例ID。
  vpc_attachment.cloud_connection_region_id
    string    云连接实例RegionID。
  vpc_attachment.cloud_connection_site_code
    string    云连接实例站点。
  vpc_attachment.vpc_id
    string    VPC的ID。
  vpc_attachment.vpc_project_id
    string    VPC的项目ID。
  vpc_attachment.vpc_virsubnet_id
    string    VPC子网的ID。
  vpc_attachment.state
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
  "request_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
  "vpc_attachment": {
    "cloud_connection_id": "a3bad42033b84e269e9bbdf67aa8e72b",
    "cloud_connection_region_id": "cn-north-4",
    "cloud_connection_site_code": "cn-north-4",
    "created_at": "2024-06-05T07:08:09.479Z",
    "description": "description",
    "domain_id": "521bb3d98bed4c6c9ee8669bd0620f76",
    "id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
    "name": "name",
    "state": "AVAILABLE",
    "updated_at": "2024-06-05T07:08:09.479Z",
    "vpc_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
    "vpc_project_id": "32f7402e18154ce5861c9989df956394",
    "vpc_virsubnet_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
