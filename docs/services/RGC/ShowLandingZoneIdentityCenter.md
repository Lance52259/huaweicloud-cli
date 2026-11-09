# ShowLandingZoneIdentityCenter

查询当前客户的Identity Center用户信息。

- 云服务：RGC（RGC）
- 接口版本：v1
- 请求方式：`GET /v1/landing-zone/identity-center`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
```

## 请求示例

```bash
hcloud RGC ShowLandingZoneIdentityCenter --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  identity_store_id
    string    Identity Center目录ID。
  user_portal_url
    string    Identity Center登录URL。
  permission_sets.[N].permission_set_id
    string    权限集ID。
  permission_sets.[N].permission_set_name
    string    权限集名称。
  permission_sets.[N].description
    string    权限集描述。
  groups.[N].group_id
    string    Identity Center的用户组ID。
  groups.[N].group_name
    string    用户组名称。
  groups.[N].description
    string    Identity Center的用户组描述信息。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "groups": [
    {
      "description": "string",
      "group_id": "string",
      "group_name": "string"
    }
  ],
  "identity_store_id": "string",
  "permission_sets": [
    {
      "description": "string",
      "permission_set_id": "string",
      "permission_set_name": "string"
    }
  ],
  "user_portal_url": "string"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "details": [
    {
      "error_code": "string",
      "error_msg": "string"
    }
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
