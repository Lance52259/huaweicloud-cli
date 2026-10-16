# ShowAuthConfig

Queries the configuration of an authentication-based login mode.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v2/{{project_id}}/auth-config/method-config`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --auth_type
    optional    string    query    Authentication type. **LOCAL_PASSWORD**: local password authentication; **KERBEROS**: Windows AD authentication; **LDAP**: third-party LDAP authentication; **CLIENT_TOKEN**: token authentication of the Golden Auditing UKEY client; **OAUTH2**: third-party SSO authentication; **SAML2**: SAML 2.0 authentication.
```

## Examples

```bash
hcloud Workspace ShowAuthConfig --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    Authentication configuration ID.
  auth_type
    string    Authentication type.
    **LOCAL_PASSWORD**: local password authentication
    **KERBEROS**: Windows AD authentication
    **LDAP**: third-party LDAP authentication
    **CLIENT_TOKEN**: Ukey client token authentication
    **OAUTH2**: third-party SSO authentication
  enable
    boolean    Status.
  is_multi_domain_authenticate_enabled
    boolean    Status.
  radius_gateway_config.enable
    boolean    Enabled or not.
  radius_gateway_config.app_id
    string    Username.
  radius_gateway_config.cert_domain_name
    string    Certificate domain name.
  radius_gateway_config.token_url
    string    URL for obtaining the token.
  radius_gateway_config.verification_cipher_url
    string    URL for obtaining the verification code.
  radius_gateway_config.auth_type
    string    Authentication type.
  radius_gateway_config.assist_auth_type
    string    Auxiliary authentication type.
  radius_gateway_config.expiration
    string    Expiration time.
  third_party_auth_config.[N].update_type
    string    Updates the authentication configuration type. This parameter is used when the authentication type is third-party SSO authentication.
  third_party_auth_config.[N].enable
    boolean    Enabled or not.
  third_party_auth_config.[N].update_object
    string    Updates the object that uses the authentication configuration. This parameter is used when the authentication type is third-party SSO authentication.
  third_party_auth_config.[N].auth_type
    string    Authentication type.
  third_party_auth_config.[N].client_interface_config.apply_platform
    string    Application platform.
  third_party_auth_config.[N].client_interface_config.id
    string    ID.
  third_party_auth_config.[N].client_interface_config.name
    string    Name.
  third_party_auth_config.[N].client_interface_config.type
    string    Type.
  third_party_auth_config.[N].client_interface_config.results.{*}
    string    Result.
  third_party_auth_config.[N].client_interface_config.pagination.{*}
    object    Pagination information.
  third_party_auth_config.[N].client_interface_config.request.method
    string    Method.
  third_party_auth_config.[N].client_interface_config.request.params.{*}
    string    Request parameter.
  third_party_auth_config.[N].client_interface_config.request.headers.{*}
    string    Request header information.
  third_party_auth_config.[N].client_interface_config.request.body
    string    Request body.
  third_party_auth_config.[N].client_interface_config.request.url
    string    URL.
  third_party_auth_config.[N].client_interface_config.request.configs.{*}
    object    Configuration.
  third_party_auth_config.[N].client_interface_config.response
    string    Response.
  third_party_auth_config.[N].client_interface_config.result_check
    string    Check result.
  third_party_auth_config.[N].server_interface_config.apply_platform
    string    Application platform.
  third_party_auth_config.[N].server_interface_config.id
    string    ID.
  third_party_auth_config.[N].server_interface_config.name
    string    Name.
  third_party_auth_config.[N].server_interface_config.type
    string    Type.
  third_party_auth_config.[N].server_interface_config.results.{*}
    string    Result.
  third_party_auth_config.[N].server_interface_config.pagination.{*}
    object    Pagination information.
  third_party_auth_config.[N].server_interface_config.request.method
    string    Method.
  third_party_auth_config.[N].server_interface_config.request.params.{*}
    string    Request parameter.
  third_party_auth_config.[N].server_interface_config.request.headers.{*}
    string    Request header information.
  third_party_auth_config.[N].server_interface_config.request.body
    string    Request body.
  third_party_auth_config.[N].server_interface_config.request.url
    string    URL.
  third_party_auth_config.[N].server_interface_config.request.configs.{*}
    object    Configuration.
  third_party_auth_config.[N].server_interface_config.response
    string    Response.
  third_party_auth_config.[N].server_interface_config.result_check
    string    Check result.
  third_party_auth_config.[N].third_password_update_type
    string    Updates the authentication configuration type. This parameter is used when the authentication type is third-party password authentication. **ADD**: adding; **UPDATE**: modifying; **DELETE**: deleting
  third_party_auth_config.[N].custom_definition
    string    Custom interface configuration.
  third_party_auth_config.[N].oauth_configs
    string    OAuth 2.0 configuration.
  third_party_auth_config.[N].ldap_configs.[N].host
    string    Host.
  third_party_auth_config.[N].ldap_configs.[N].port
    integer    Port number. The value ranges from 1 to 65535. The default value is 389.
  third_party_auth_config.[N].ldap_configs.[N].base_dn
    string    **base_dn**.
  third_party_auth_config.[N].ldap_configs.[N].administrator_dn
    string    Administrator DN.
  third_party_auth_config.[N].ldap_configs.[N].administrator_password
    string    Administrator password.
  third_party_auth_config.[N].ldap_configs.[N].user_dn
    string    User DN.
  third_party_auth_config.[N].ldap_configs.[N].use_ssl
    boolean    Whether to enable SSL.
  third_party_auth_config.[N].ldap_configs.[N].cert_content
    string    Certificate.
  third_party_auth_config.[N].ldap_configs.[N].username_attribute
    string    Username attribute.
  third_party_auth_config.[N].ldap_configs.[N].object_class
    string    User object class.
  third_party_auth_config.[N].ldap_configs.[N].security_type
    string    Security type.
  third_party_auth_config.[N].third_password_name
    string    Updates the object that uses the authentication configuration. This parameter is used when the authentication type is third-party password authentication.
  emergency_login_mode
    string    Emergency login mode.
  sms_login_enabled
    boolean    Switch of login using an SMS verification code.
  login_captcha.enabled
    boolean    Whether to enable the slider CAPTCHA.
  login_captcha.trigger_threshold
    integer    When the number of failed login attempts reaches the value of **trigger_threshold**, verification code authentication is required. This parameter is meaningless when the verification code authentication is not enabled. If it is enabled and this parameter is not specified, the default value **3** is used.
  saml2_auth_config.identity_provider
    string    Identity provider name.
  saml2_auth_config.access_server_address
    string    Access server address.
  saml2_auth_config.unique_user_identifier
    string    Unique user identifier.
  saml2_auth_config.idp_metadata_info.id
    string    IDP metadata ID
  saml2_auth_config.idp_metadata_info.file_name
    string    IDP metadata file name.
  saml2_auth_config.idp_metadata_info.content
    string    IDP metadata content (Base64).
  saml2_auth_config.idp_metadata_info.content_length
    number    Metadata size (in bytes). The maximum size is 1 MB.
  saml2_auth_config.idp_metadata_info.create_time
    integer    Creation timestamp.
  saml2_auth_config.idp_metadata_info.update_time
    integer    Update timestamp.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "enable": true
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
