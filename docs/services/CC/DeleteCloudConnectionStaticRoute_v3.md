# DeleteCloudConnectionStaticRoute

删除云连接静态路由。

- 云服务：CC（CC）
- 接口版本：v3
- 请求方式：`DELETE /v3/{{domain_id}}/ccaas/cloud-connection/{{cloud_connection_id}}/static-routes/{{id}}`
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
```

## 请求示例

```bash
hcloud CC DeleteCloudConnectionStaticRoute/v3 --cli-profile=profileName --cloud_connection_id=value --domain_id=value --id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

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
