# ChangeCloudConnectionStaticRouteNexthops

更新云连接静态路由下一跳连接。

- 云服务：CC（CC）
- 接口版本：v3
- 请求方式：`POST /v3/{{domain_id}}/ccaas/cloud-connection/{{cloud_connection_id}}/static-routes/{{id}}/change-nexthops`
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
  --static_route
    required    object    body    -
  --static_route.attachments.[N]
    required    object    body    下一跳连接的列表。
  --static_route.attachments.[N].attachment_id
    required    string    body    云连接的attachmentId。
  --static_route.attachments.[N].attachment_instance_type
    required    string    body    云连接连接的资源类型。
    vpc: VPC。
    vpn: VPN。
    dc_gateway: 专线网关。
  --static_route.attachments.[N].priority
    required    integer    body    路由优先级，0表示备，1表示主。默认为1。
  --static_route.is_blackhole
    required    boolean    body    是否为黑洞路由，默认为false
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CC ChangeCloudConnectionStaticRouteNexthops/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CC ChangeCloudConnectionStaticRouteNexthops/v3 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "static_route": {
      "attachments": [
        {
          "attachment_id": "value",
          "attachment_instance_type": "value",
          "priority": 1
        }
      ],
      "is_blackhole": true
    }
  },
  "path": {
    "cloud_connection_id": "value",
    "domain_id": "value",
    "id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CC ChangeCloudConnectionStaticRouteNexthops/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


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
