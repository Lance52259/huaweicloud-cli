# GetSpConfigurationForDirectory

查询服务提供商配置信息。此操作只能由组织的管理账号或作为服务委托管理员的成员账号调用。

- 云服务：IdentityCenterStore（IdentityCenterStore）
- 接口版本：v1
- 请求方式：`GET /v1/identity-stores/{{identity_store_id}}/sp-config`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --X-Security-Token
    optional    string    header    如果正在使用临时安全凭据，则此header是必需的，该值是临时安全凭据的安全令牌（会话令牌）。
  --identity_store_id
    required    string    path    身份源的全局唯一标识符（ID）
```

## 请求示例

```bash
hcloud IdentityCenterStore GetSpConfigurationForDirectory --cli-profile=profileName --identity_store_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  sp_oidc_config
    string    服务提供商OIDC配置信息
  sp_oidc_config.redirect_url
    string    重定向地址
  sp_saml_config
    string    服务提供商SAML配置信息
  sp_saml_config.acs_url
    string    服务提供商断言响应地址
  sp_saml_config.issuer
    string    服务提供商签发者
  sp_saml_config.metadata
    string    服务提供商元数据
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "sp_oidc_config": {
    "redirect_url": "https://cn-north-4.signin.huaweicloud.com/platform/oauth2/callback/xxxxx"
  },
  "sp_saml_config": {
    "acs_url": "https://cn-north-4-signin.huaweicloud.com/v1/platform/saml/acs/xxxxx",
    "issuer": "https://cn-north-4.signin.huaweicloud.com/platform/saml/xxxxx",
    "metadata": "\u003c?xml version=\"1.0\" encoding=\"UTF-8\"?\u003e\u003cmd:EntityDescriptor xmlns:md=\"urn:oasis:names:tc:SAML:2.0:metadata\" entityID=\"https:xxxxxx\"\u003exxxxx\u003c/md:EntityDescriptor\u003e"
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
