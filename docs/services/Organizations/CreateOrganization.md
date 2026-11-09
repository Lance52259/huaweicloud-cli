# CreateOrganization

创建组织。调用此接口的账号将自动成为新组织的管理账号，调用此接口的账号凭证必须是新组织管理账号的账号凭证。

- 云服务：Organizations（Organizations）
- 接口版本：v1
- 请求方式：`POST /v1/organizations`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --X-Security-Token
    optional    string    header    如果正在使用临时安全凭据，则此header是必需的，该值是临时安全凭据的安全令牌（会话令牌）。
```

## 请求示例

```bash
hcloud Organizations CreateOrganization --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  organization.id
    string    组织的唯一标识符（ID）。
  organization.urn
    string    组织的统一资源名称。
  organization.management_account_id
    string    组织管理账号的唯一标识符（ID）。
  organization.management_account_name
    string    组织的管理账号的名称。
  organization.created_at
    string    组织的创建时间。
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "organization": {
    "created_at": "2022-08-24T06:31:46Z",
    "id": "o-fhkmi6mek7wlqdp6nideqhb47qwtjdsv",
    "management_account_id": "0a6d25d23900d45c0faac010e0fb4de0",
    "management_account_name": "paas_iam_573331",
    "urn": "organizations::0a6d25d23900d45c0faac010e0fb4de0:organization:o-fhkmi6mek7wlqdp6nideqhb47qwtjdsv"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
