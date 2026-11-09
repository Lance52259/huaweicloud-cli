# ListExternalIdPConfigurationsForDirectory

查询外部身份提供商配置。此操作只能由组织的管理账号或作为服务委托管理员的成员账号调用。

- 云服务：IdentityCenterStore（IdentityCenterStore）
- 接口版本：v1
- 请求方式：`GET /v1/identity-stores/{{identity_store_id}}/external-idp`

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
hcloud IdentityCenterStore ListExternalIdPConfigurationsForDirectory --cli-profile=profileName --identity_store_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  associations.[N].idp_certificate_ids.[N].certificate_id
    string    证书全局唯一标识符（ID）
  associations.[N].idp_certificate_ids.[N].status
    string    证书状态
  associations.[N].idp_id
    string    身份提供商对应的全局唯一标识符（ID）
  associations.[N].idp_saml_config
    string    身份提供商配置信息
  associations.[N].idp_saml_config.entity_id
    string    身份提供商发布者标识
  associations.[N].idp_saml_config.login_url
    string    身份提供商登录链接
  associations.[N].idp_saml_config.want_request_signed
    boolean    是否要求SAML请求签名验证
  associations.[N].is_enabled
    boolean    是否启用身份提供商
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "associations": [
    {
      "idp_certificate_ids": [
        {
          "certificate_id": "553523a6-ebde-4570-9409-xxxxxx",
          "status": "ACTIVE"
        }
      ],
      "idp_id": "a48e3f1b-59f8-4b8f-9944-795xxx",
      "idp_saml_config": {
        "entity_id": "https://sts.windows.net/36118e7b-55b4-4a70-8d9f-xxxxx/",
        "login_url": "https://login.microsoftonline.com/36118e7b-55b4-4a70-xxxxxx/saml2",
        "want_request_signed": false
      },
      "is_enabled": true
    }
  ]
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
