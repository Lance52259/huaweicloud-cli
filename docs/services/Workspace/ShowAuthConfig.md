# ShowAuthConfig

查询认证登录方式配置信息。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/auth-config/method-config`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --auth_type
    optional    string    query    认证类型。LOCAL_PASSWORD：本地密码认证模式，KERBEROS：Windows AD认证模式，LDAP：第三方LDAP模式，CLIENT_TOKEN：金审UKEY客户端Token认证模式，OAUTH2：第三方单点登录模式，SAML2：SAML 2.0 认证。
```

## 请求示例

```bash
hcloud Workspace ShowAuthConfig --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    认证配置ID。
  auth_type
    string    认证类型
    LOCAL_PASSWORD：本地密码认证模式
    KERBEROS：Windows AD认证模式
    LDAP：第三方LDAP模式
    CLIENT_TOKEN：金审UKEY客户端Token认证模式
    OAUTH2：第三方单点登录模式
  enable
    boolean    当前状态。
  is_multi_domain_authenticate_enabled
    boolean    当前状态。
  radius_gateway_config.enable
    boolean    是否启用。
  radius_gateway_config.app_id
    string    用户名。
  radius_gateway_config.cert_domain_name
    string    证书域名。
  radius_gateway_config.token_url
    string    获取token地址。
  radius_gateway_config.verification_cipher_url
    string    获取验证码地址。
  radius_gateway_config.auth_type
    string    认证类型。
  radius_gateway_config.assist_auth_type
    string    辅助认证类型。
  radius_gateway_config.expiration
    string    过期时间。
  third_party_auth_config.[N].update_type
    string    更新认证配置类型，认证类型为第三方单点登录时使用。
  third_party_auth_config.[N].enable
    boolean    是否启用。
  third_party_auth_config.[N].update_object
    string    更新认证配置对象，认证类型为第三方单点登录时使用。
  third_party_auth_config.[N].auth_type
    string    认证类型。
  third_party_auth_config.[N].client_interface_config.apply_platform
    string    应用平台。
  third_party_auth_config.[N].client_interface_config.id
    string    ID。
  third_party_auth_config.[N].client_interface_config.name
    string    名称。
  third_party_auth_config.[N].client_interface_config.type
    string    类型。
  third_party_auth_config.[N].client_interface_config.results.{*}
    string    结果。
  third_party_auth_config.[N].client_interface_config.pagination.{*}
    object    分页信息。
  third_party_auth_config.[N].client_interface_config.request.method
    string    方法。
  third_party_auth_config.[N].client_interface_config.request.params.{*}
    string    请求参数。
  third_party_auth_config.[N].client_interface_config.request.headers.{*}
    string    请求头信息。
  third_party_auth_config.[N].client_interface_config.request.body
    string    请求体。
  third_party_auth_config.[N].client_interface_config.request.url
    string    URL。
  third_party_auth_config.[N].client_interface_config.request.configs.{*}
    object    配置。
  third_party_auth_config.[N].client_interface_config.response
    string    响应。
  third_party_auth_config.[N].client_interface_config.result_check
    string    检查结果。
  third_party_auth_config.[N].server_interface_config.apply_platform
    string    应用平台。
  third_party_auth_config.[N].server_interface_config.id
    string    ID。
  third_party_auth_config.[N].server_interface_config.name
    string    名称。
  third_party_auth_config.[N].server_interface_config.type
    string    类型。
  third_party_auth_config.[N].server_interface_config.results.{*}
    string    结果。
  third_party_auth_config.[N].server_interface_config.pagination.{*}
    object    分页信息。
  third_party_auth_config.[N].server_interface_config.request.method
    string    方法。
  third_party_auth_config.[N].server_interface_config.request.params.{*}
    string    请求参数。
  third_party_auth_config.[N].server_interface_config.request.headers.{*}
    string    请求头信息。
  third_party_auth_config.[N].server_interface_config.request.body
    string    请求体。
  third_party_auth_config.[N].server_interface_config.request.url
    string    URL。
  third_party_auth_config.[N].server_interface_config.request.configs.{*}
    object    配置。
  third_party_auth_config.[N].server_interface_config.response
    string    响应。
  third_party_auth_config.[N].server_interface_config.result_check
    string    检查结果。
  third_party_auth_config.[N].third_password_update_type
    string    更新认证配置类型，认证类型为第三方密码时使用。ADD代表新增，UPDATE代表修改，DELETE代表删除。
  third_party_auth_config.[N].custom_definition
    string    自定义接口配置。
  third_party_auth_config.[N].oauth_configs
    string    oauth2配置。
  third_party_auth_config.[N].ldap_configs.[N].host
    string    host。
  third_party_auth_config.[N].ldap_configs.[N].port
    integer    端口,取值范围1-65535,默认389。
  third_party_auth_config.[N].ldap_configs.[N].base_dn
    string    base_dn。
  third_party_auth_config.[N].ldap_configs.[N].administrator_dn
    string    管理员dn。
  third_party_auth_config.[N].ldap_configs.[N].administrator_password
    string    管理员密码。
  third_party_auth_config.[N].ldap_configs.[N].user_dn
    string    用户dn。
  third_party_auth_config.[N].ldap_configs.[N].use_ssl
    boolean    是否启用ssl。
  third_party_auth_config.[N].ldap_configs.[N].cert_content
    string    证书。
  third_party_auth_config.[N].ldap_configs.[N].username_attribute
    string    用户名属性。
  third_party_auth_config.[N].ldap_configs.[N].object_class
    string    用户ObjectClass。
  third_party_auth_config.[N].ldap_configs.[N].security_type
    string    安全类型。
  third_party_auth_config.[N].third_password_name
    string    更新认证配置对象，认证类型为第三方密码时使用。
  emergency_login_mode
    string    应急登录模式。
  sms_login_enabled
    boolean    短信验证码登录开关。
  login_captcha.enabled
    boolean    是否开启滑块验证码。
  login_captcha.trigger_threshold
    integer    用户登录失败 trigger_threshold 次后开始要求验证码认证。验证码不启用时无意义，启用时若不传默认为 3。
  saml2_auth_config.identity_provider
    string    身份提供者名称。
  saml2_auth_config.access_server_address
    string    接入服务器地址。
  saml2_auth_config.unique_user_identifier
    string    唯一用户标识符。
  saml2_auth_config.idp_metadata_info.id
    string    IDP元数据id。
  saml2_auth_config.idp_metadata_info.file_name
    string    IDP元数据文件名称。
  saml2_auth_config.idp_metadata_info.content
    string    IDP元数据内容（base64）。
  saml2_auth_config.idp_metadata_info.content_length
    number    元数据大小（字节数），最大1M。
  saml2_auth_config.idp_metadata_info.create_time
    integer    创建时间戳。
  saml2_auth_config.idp_metadata_info.update_time
    integer    更新时间戳。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "enable": true
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
