# ShowPermission

检索指定资源类型的共享资源指定版本的权限内容，如果不指定权限版本，则返回默认版本的权限内容。

- 云服务：RAM（RAM）
- 接口版本：v1
- 请求方式：`GET /v1/permissions/{{permission_id}}`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --X-Security-Token
    optional    string    header    如果正在使用临时安全凭据，则此header是必需的，该值是临时安全凭据的安全令牌（会话令牌）。
  --permission_id
    required    string    path    共享资源权限的ID。
  --permission_version
    optional    integer    query    资源权限版本。
```

## 请求示例

```bash
hcloud RAM ShowPermission --cli-profile=profileName --permission_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  permission.id
    string    权限ID。
  permission.name
    string    权限名称。
  permission.resource_type
    string    资源类型。
  permission.content
    string    权限的影响和行为。
  permission.is_resource_type_default
    boolean    该权限是否是此资源类型的默认权限。
  permission.created_at
    string    权限的创建时间。
  permission.updated_at
    string    最后一次更新权限的时间。
  permission.permission_urn
    string    权限URN。
  permission.permission_type
    string    权限类型。
  permission.default_version
    boolean    此权限是否为默认版本。
  permission.version
    integer    权限版本。
  permission.status
    string    权限的状态
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "permission": {
    "content": "string",
    "created_at": "2022-08-22T11:40:31.871Z",
    "default_version": false,
    "id": "string",
    "is_resource_type_default": true,
    "name": "string",
    "permission_type": "string",
    "permission_urn": "string",
    "resource_type": "string",
    "status": "string",
    "updated_at": "2022-08-22T11:40:31.871Z",
    "version": 1
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
