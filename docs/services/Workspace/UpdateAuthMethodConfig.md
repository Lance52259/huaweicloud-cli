# UpdateAuthMethodConfig

更新认证策略配置信息。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/auth-config/method-config`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --auth_type
    optional    string    body    认证类型。
    RADIUS_GATEWAY：短信辅助认证
    OAUTH2:OAUTH2认证
    CLIENT_TOKEN:本地token认证
    USER_PASSWORD:密码认证类型
    SAML2:SAML 2.0 联邦认证
  --emergency_login_mode
    optional    string    body    应急登录模式。
  --id
    optional    string    body    认证配置id。
  --is_multi_domain_authenticate_enabled
    optional    boolean    body    是否支持多域。
  --login_captcha.enabled
    optional    boolean    body    是否开启滑块验证码。
  --login_captcha.trigger_threshold
    optional    integer    body    用户登录失败 trigger_threshold 次后开始要求验证码认证。验证码不启用时无意义，启用时若不传默认为 3。
  --radius_gateway_config.app_id
    optional    string    body    用户名。
  --radius_gateway_config.cert_content
    optional    string    body    证书内容（PEM）。
  --radius_gateway_config.enable
    optional    boolean    body    是否启用。
  --radius_gateway_config.password
    optional    string    body    密码。
  --radius_gateway_config.token_url
    optional    string    body    获取token地址。
  --radius_gateway_config.verification_cipher_url
    optional    string    body    获取验证码地址。
  --saml2_auth_config.access_server_address
    optional    string    body    接入服务器地址。
  --saml2_auth_config.identity_provider
    optional    string    body    身份提供者名称。
  --saml2_auth_config.idp_metadata_info.content
    optional    string    body    IDP元数据内容（base64）。
  --saml2_auth_config.idp_metadata_info.content_length
    optional    number    body    元数据大小（字节数），最大1M。
  --saml2_auth_config.idp_metadata_info.create_time
    optional    integer    body    创建时间戳。
  --saml2_auth_config.idp_metadata_info.file_name
    optional    string    body    IDP元数据文件名称。
  --saml2_auth_config.idp_metadata_info.id
    optional    string    body    IDP元数据id。
  --saml2_auth_config.idp_metadata_info.update_time
    optional    integer    body    更新时间戳。
  --saml2_auth_config.unique_user_identifier
    optional    string    body    唯一用户标识符。
  --sms_login_enabled
    optional    boolean    body    短信验证码登录开关。
  --third_party_auth_config.auth_type
    optional    string    body    认证类型。
  --third_party_auth_config.client_interface_config.apply_platform
    optional    string    body    应用平台。
  --third_party_auth_config.client_interface_config.id
    optional    string    body    ID。
  --third_party_auth_config.client_interface_config.name
    optional    string    body    名称。
  --third_party_auth_config.client_interface_config.pagination.{*}
    optional    object    body    分页信息。
  --third_party_auth_config.client_interface_config.request.body
    optional    string    body    请求体。
  --third_party_auth_config.client_interface_config.request.configs.{*}
    optional    object    body    配置。
  --third_party_auth_config.client_interface_config.request.headers.{*}
    optional    string    body    请求头信息。
  --third_party_auth_config.client_interface_config.request.method
    optional    string    body    方法。
  --third_party_auth_config.client_interface_config.request.params.{*}
    optional    string    body    请求参数。
  --third_party_auth_config.client_interface_config.request.url
    optional    string    body    URL。
  --third_party_auth_config.client_interface_config.response
    optional    string    body    响应。
  --third_party_auth_config.client_interface_config.result_check
    optional    string    body    检查结果。
  --third_party_auth_config.client_interface_config.results.{*}
    optional    string    body    结果。
  --third_party_auth_config.client_interface_config.type
    optional    string    body    类型。
  --third_party_auth_config.custom_definition
    optional    string    body    自定义接口配置。
  --third_party_auth_config.enable
    optional    boolean    body    是否启用。
  --third_party_auth_config.ldap_configs.[N].administrator_dn
    optional    string    body    管理员dn。
  --third_party_auth_config.ldap_configs.[N].administrator_password
    optional    string    body    管理员密码。
  --third_party_auth_config.ldap_configs.[N].base_dn
    optional    string    body    base_dn。
  --third_party_auth_config.ldap_configs.[N].cert_content
    optional    string    body    证书。
  --third_party_auth_config.ldap_configs.[N].host
    optional    string    body    host。
  --third_party_auth_config.ldap_configs.[N].object_class
    optional    string    body    用户ObjectClass。
  --third_party_auth_config.ldap_configs.[N].port
    optional    integer    body    端口,取值范围1-65535,默认389。
  --third_party_auth_config.ldap_configs.[N].security_type
    optional    string    body    安全类型。
  --third_party_auth_config.ldap_configs.[N].use_ssl
    optional    boolean    body    是否启用ssl。
  --third_party_auth_config.ldap_configs.[N].user_dn
    optional    string    body    用户dn。
  --third_party_auth_config.ldap_configs.[N].username_attribute
    optional    string    body    用户名属性。
  --third_party_auth_config.oauth_configs
    optional    string    body    oauth2配置。
  --third_party_auth_config.server_interface_config.apply_platform
    optional    string    body    应用平台。
  --third_party_auth_config.server_interface_config.id
    optional    string    body    ID。
  --third_party_auth_config.server_interface_config.name
    optional    string    body    名称。
  --third_party_auth_config.server_interface_config.pagination.{*}
    optional    object    body    分页信息。
  --third_party_auth_config.server_interface_config.request.body
    optional    string    body    请求体。
  --third_party_auth_config.server_interface_config.request.configs.{*}
    optional    object    body    配置。
  --third_party_auth_config.server_interface_config.request.headers.{*}
    optional    string    body    请求头信息。
  --third_party_auth_config.server_interface_config.request.method
    optional    string    body    方法。
  --third_party_auth_config.server_interface_config.request.params.{*}
    optional    string    body    请求参数。
  --third_party_auth_config.server_interface_config.request.url
    optional    string    body    URL。
  --third_party_auth_config.server_interface_config.response
    optional    string    body    响应。
  --third_party_auth_config.server_interface_config.result_check
    optional    string    body    检查结果。
  --third_party_auth_config.server_interface_config.results.{*}
    optional    string    body    结果。
  --third_party_auth_config.server_interface_config.type
    optional    string    body    类型。
  --third_party_auth_config.third_password_name
    optional    string    body    更新认证配置对象，认证类型为第三方密码时使用。
  --third_party_auth_config.third_password_update_type
    optional    string    body    更新认证配置类型，认证类型为第三方密码时使用。ADD代表新增，UPDATE代表修改，DELETE代表删除。
  --third_party_auth_config.update_object
    optional    string    body    更新认证配置对象，认证类型为第三方单点登录时使用。
  --third_party_auth_config.update_type
    optional    string    body    更新认证配置类型，认证类型为第三方单点登录时使用。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Workspace UpdateAuthMethodConfig --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace UpdateAuthMethodConfig --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "auth_type": "RADIUS_GATEWAY",
    "emergency_login_mode": "string",
    "id": "string",
    "is_multi_domain_authenticate_enabled": true,
    "login_captcha": {
      "enabled": true,
      "trigger_threshold": 0
    },
    "radius_gateway_config": {
      "app_id": "string",
      "cert_content": "string",
      "enable": true,
      "password": "string",
      "token_url": "string",
      "verification_cipher_url": "string"
    },
    "saml2_auth_config": {
      "access_server_address": "https://xxx.xxx.xxx.xxx",
      "identity_provider": "Entra ID",
      "idp_metadata_info": {
        "content": "MIIDcjCCAlq...",
        "content_length": 1024,
        "create_time": 1741330304,
        "file_name": "idp-metadata.xml",
        "id": "000a7711f04xxxxxxxxxxb0733d87421",
        "update_time": 1741330304
      },
      "unique_user_identifier": "http://schemas.xmlsoap.org/ws/2005/05/identity/claims/name"
    },
    "sms_login_enabled": true,
    "third_party_auth_config": {
      "auth_type": "string",
      "client_interface_config": {
        "apply_platform": "string",
        "id": "string",
        "name": "string",
        "pagination": {
          "{*}": "value"
        },
        "request": {
          "body": "string",
          "configs": {
            "{*}": "value"
          },
          "headers": {
            "{*}": "value"
          },
          "method": "string",
          "params": {
            "{*}": "value"
          },
          "url": "string"
        },
        "response": "string",
        "result_check": "string",
        "results": {
          "{*}": "value"
        },
        "type": "string"
      },
      "custom_definition": "string",
      "enable": true,
      "ldap_configs": [
        {
          "administrator_dn": "string",
          "administrator_password": "string",
          "base_dn": "string",
          "cert_content": "string",
          "host": "string",
          "object_class": "string",
          "port": 0,
          "security_type": "USE_SSL",
          "use_ssl": true,
          "user_dn": "string",
          "username_attribute": "string"
        }
      ],
      "oauth_configs": "string",
      "server_interface_config": {
        "apply_platform": "string",
        "id": "string",
        "name": "string",
        "pagination": {
          "{*}": "value"
        },
        "request": {
          "body": "string",
          "configs": {
            "{*}": "value"
          },
          "headers": {
            "{*}": "value"
          },
          "method": "string",
          "params": {
            "{*}": "value"
          },
          "url": "string"
        },
        "response": "string",
        "result_check": "string",
        "results": {
          "{*}": "value"
        },
        "type": "string"
      },
      "third_password_name": "string",
      "third_password_update_type": "ADD",
      "update_object": "string",
      "update_type": "string"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Workspace UpdateAuthMethodConfig --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  project_id
    string    项目ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "project_id": "0e575d8e1a00f4742f70c00589a0ebdc"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
