# CreateCloudConnectionStaticRoute

创建云连接的静态路由。

- 云服务：CC（CC）
- 接口版本：v3
- 请求方式：`POST /v3/{{domain_id}}/ccaas/cloud-connection/{{cloud_connection_id}}/static-routes`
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
  --static_route.attachments.[N]
    required    array<string>    body    下一跳连接的列表。
  --static_route.destination
    required    string    body    目的地址。
  --static_route.is_blackhole
    required    boolean    body    是否为黑洞路由，默认为false
  --static_route.segment_id
    required    string    body    云连接的平面Id。
  --static_route.description
    optional    string    body    实例描述。不支持 <>。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CC CreateCloudConnectionStaticRoute/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CC CreateCloudConnectionStaticRoute/v3 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "static_route": {
      "attachments": [
        {}
      ],
      "description": "description",
      "destination": "192.168.0.0/24",
      "is_blackhole": true,
      "segment_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b"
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
hcloud CC CreateCloudConnectionStaticRoute/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 202）字段：

```text
  request_id
    string    请求ID。
  static_route.id
    string    实例ID。
  static_route.domain_id
    string    实例所属账号ID。
  static_route.cloud_connection_id
    string    云连接实例ID。
  static_route.segment_id
    string    云连接的平面Id。
  static_route.description
    string    实例描述。不支持 <>。
  static_route.state
    string    云连接静态路由状态。
    - AVAILABLE (可用)
    - CREATING (创建中)
    - UPDATING (更新中)
    - DELETING (删除中)
    - FAILED (失败)
    - DELETED (已删除)
  static_route.created_at
    string    实例创建时间。UTC时间格式，yyyy-MM-ddTHH:mm:ss。
  static_route.updated_at
    string    实例更新时间。UTC时间格式，yyyy-MM-ddTHH:mm:ss。
  static_route.destination
    string    目的地址。
  static_route.attachments.[N]
    array<string>    下一跳连接的列表。
  static_route.is_blackhole
    boolean    是否为黑洞路由，默认为false
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "request_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
  "static_route": {
    "attachments": [
      {
        "attachment_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
        "attachment_instance_type": "vpc",
        "priority": 1
      }
    ],
    "cloud_connection_id": "a3bad42033b84e269e9bbdf67aa8e72b",
    "created_at": "2025-06-05T12:58:39.518Z",
    "description": "description",
    "destination": "192.168.0.0/24",
    "domain_id": "521bb3d98bed4c6c9ee8669bd0620f76",
    "id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
    "is_blackhole": false,
    "state": "AVAILABLE",
    "updated_at": "2025-06-05T12:58:39.518Z"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
