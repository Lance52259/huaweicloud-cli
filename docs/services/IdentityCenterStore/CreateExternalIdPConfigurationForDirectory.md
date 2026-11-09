# CreateExternalIdPConfigurationForDirectory

创建外部身份提供商配置。此操作只能由组织的管理账号或作为服务委托管理员的成员账号调用。

- 云服务：IdentityCenterStore（IdentityCenterStore）
- 接口版本：v1
- 请求方式：`POST /v1/identity-stores/{{identity_store_id}}/external-idp`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --X-Security-Token
    optional    string    header    如果正在使用临时安全凭据，则此header是必需的，该值是临时安全凭据的安全令牌（会话令牌）。
  --identity_store_id
    required    string    path    身份源的全局唯一标识符（ID）
  --idp_certificate
    optional    string    body    身份提供商证书，与身份提供商SAML配置联合使用
  --idp_saml_config.entity_id
    optional    string    body    身份提供商发布者标识
  --idp_saml_config.login_url
    optional    string    body    身份提供商登录链接
  --idp_saml_metadata
    optional    string    body    身份提供商SAML元数据，与身份提供商SAML配置二选一
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud IdentityCenterStore CreateExternalIdPConfigurationForDirectory --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IdentityCenterStore CreateExternalIdPConfigurationForDirectory --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "idp_certificate": "string",
    "idp_saml_config": {
      "entity_id": "string",
      "login_url": "string"
    },
    "idp_saml_metadata": "string"
  },
  "path": {
    "identity_store_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud IdentityCenterStore CreateExternalIdPConfigurationForDirectory --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  hws_sp_saml_config
    string    服务提供商配置信息
  hws_sp_saml_config.acs_url
    string    服务提供商断言响应地址
  hws_sp_saml_config.issuer
    string    服务提供商签发者
  hws_sp_saml_config.metadata
    string    服务提供商元数据
  idp_certificate_id
    string    身份提供商证书全局唯一标识符（ID)
  idp_certificate_ids.[N]
    array<string>    身份提供商证书全局唯一标识符列表
  idp_id
    string    外部身份提供商的全局唯一标识符（ID）
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "hws_sp_saml_config": {
    "acs_url": "https://cn-north-4-signin.huaweicloud.com/v1/platform/saml/acs/xxxxxxx",
    "issuer": "https://cn-north-4.signin.huaweicloud.com/platform/saml/xxxxxx",
    "metadata": "\u003c?xml version=\"1.0\" encoding=\"UTF-8\"?\u003exxxxxxx\u003c/md:EntityDescriptor\u003e"
  },
  "idp_certificate_id": "553523a6-ebde-4570-xxxxxxx",
  "idp_certificate_ids": [
    "553523a6-ebde-4570-xxxxxxx"
  ],
  "idp_id": "a48e3f1b-59f8-4b8f-xxxxxxx"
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
