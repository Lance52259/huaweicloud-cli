# UpdateAuthMethodConfig

Updates the authentication policy configuration.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/auth-config/method-config`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --auth_type
    optional    string    body    Authentication type.
    **RADIUS_GATEWAY**: SMS auxiliary authentication
    **OAUTH2**: OAuth 2.0 authentication
    **CLIENT_TOKEN**: local token authentication
    **USER_PASSWORD**: password authentication
    **SAML2**: SAML 2.0 federated authentication
  --emergency_login_mode
    optional    string    body    Emergency login mode.
  --id
    optional    string    body    Authentication configuration ID.
  --is_multi_domain_authenticate_enabled
    optional    boolean    body    Whether multiple domains are supported.
  --login_captcha.enabled
    optional    boolean    body    Whether to enable the slider CAPTCHA.
  --login_captcha.trigger_threshold
    optional    integer    body    When the number of failed login attempts reaches the value of **trigger_threshold**, verification code authentication is required. This parameter is meaningless when the verification code authentication is not enabled. If it is enabled and this parameter is not specified, the default value **3** is used.
  --radius_gateway_config.app_id
    optional    string    body    Username.
  --radius_gateway_config.cert_content
    optional    string    body    Certificate content (PEM).
  --radius_gateway_config.enable
    optional    boolean    body    Enabled or not.
  --radius_gateway_config.password
    optional    string    body    Password.
  --radius_gateway_config.token_url
    optional    string    body    URL for obtaining the token.
  --radius_gateway_config.verification_cipher_url
    optional    string    body    URL for obtaining the verification code.
  --saml2_auth_config.access_server_address
    optional    string    body    Access server address.
  --saml2_auth_config.identity_provider
    optional    string    body    Identity provider name.
  --saml2_auth_config.idp_metadata_info.content
    optional    string    body    IDP metadata content (Base64).
  --saml2_auth_config.idp_metadata_info.content_length
    optional    number    body    Metadata size (in bytes). The maximum size is 1 MB.
  --saml2_auth_config.idp_metadata_info.create_time
    optional    integer    body    Creation timestamp.
  --saml2_auth_config.idp_metadata_info.file_name
    optional    string    body    IDP metadata file name.
  --saml2_auth_config.idp_metadata_info.id
    optional    string    body    IDP metadata ID
  --saml2_auth_config.idp_metadata_info.update_time
    optional    integer    body    Update timestamp.
  --saml2_auth_config.unique_user_identifier
    optional    string    body    Unique user identifier.
  --sms_login_enabled
    optional    boolean    body    Switch of login using an SMS verification code.
  --third_party_auth_config.auth_type
    optional    string    body    Authentication type.
  --third_party_auth_config.client_interface_config.apply_platform
    optional    string    body    Application platform.
  --third_party_auth_config.client_interface_config.id
    optional    string    body    ID.
  --third_party_auth_config.client_interface_config.name
    optional    string    body    Name.
  --third_party_auth_config.client_interface_config.pagination.{*}
    optional    object    body    Pagination information.
  --third_party_auth_config.client_interface_config.request.body
    optional    string    body    Request body.
  --third_party_auth_config.client_interface_config.request.configs.{*}
    optional    object    body    Configuration.
  --third_party_auth_config.client_interface_config.request.headers.{*}
    optional    string    body    Request header information.
  --third_party_auth_config.client_interface_config.request.method
    optional    string    body    Method.
  --third_party_auth_config.client_interface_config.request.params.{*}
    optional    string    body    Request parameter.
  --third_party_auth_config.client_interface_config.request.url
    optional    string    body    URL.
  --third_party_auth_config.client_interface_config.response
    optional    string    body    Response.
  --third_party_auth_config.client_interface_config.result_check
    optional    string    body    Check result.
  --third_party_auth_config.client_interface_config.results.{*}
    optional    string    body    Result.
  --third_party_auth_config.client_interface_config.type
    optional    string    body    Type.
  --third_party_auth_config.custom_definition
    optional    string    body    Custom interface configuration.
  --third_party_auth_config.enable
    optional    boolean    body    Enabled or not.
  --third_party_auth_config.ldap_configs.[N].administrator_dn
    optional    string    body    Administrator DN.
  --third_party_auth_config.ldap_configs.[N].administrator_password
    optional    string    body    Administrator password.
  --third_party_auth_config.ldap_configs.[N].base_dn
    optional    string    body    **base_dn**.
  --third_party_auth_config.ldap_configs.[N].cert_content
    optional    string    body    Certificate.
  --third_party_auth_config.ldap_configs.[N].host
    optional    string    body    Host.
  --third_party_auth_config.ldap_configs.[N].object_class
    optional    string    body    User object class.
  --third_party_auth_config.ldap_configs.[N].port
    optional    integer    body    Port number. The value ranges from 1 to 65535. The default value is 389.
  --third_party_auth_config.ldap_configs.[N].security_type
    optional    string    body    Security type.
  --third_party_auth_config.ldap_configs.[N].use_ssl
    optional    boolean    body    Whether to enable SSL.
  --third_party_auth_config.ldap_configs.[N].user_dn
    optional    string    body    User DN.
  --third_party_auth_config.ldap_configs.[N].username_attribute
    optional    string    body    Username attribute.
  --third_party_auth_config.oauth_configs
    optional    string    body    OAuth 2.0 configuration.
  --third_party_auth_config.server_interface_config.apply_platform
    optional    string    body    Application platform.
  --third_party_auth_config.server_interface_config.id
    optional    string    body    ID.
  --third_party_auth_config.server_interface_config.name
    optional    string    body    Name.
  --third_party_auth_config.server_interface_config.pagination.{*}
    optional    object    body    Pagination information.
  --third_party_auth_config.server_interface_config.request.body
    optional    string    body    Request body.
  --third_party_auth_config.server_interface_config.request.configs.{*}
    optional    object    body    Configuration.
  --third_party_auth_config.server_interface_config.request.headers.{*}
    optional    string    body    Request header information.
  --third_party_auth_config.server_interface_config.request.method
    optional    string    body    Method.
  --third_party_auth_config.server_interface_config.request.params.{*}
    optional    string    body    Request parameter.
  --third_party_auth_config.server_interface_config.request.url
    optional    string    body    URL.
  --third_party_auth_config.server_interface_config.response
    optional    string    body    Response.
  --third_party_auth_config.server_interface_config.result_check
    optional    string    body    Check result.
  --third_party_auth_config.server_interface_config.results.{*}
    optional    string    body    Result.
  --third_party_auth_config.server_interface_config.type
    optional    string    body    Type.
  --third_party_auth_config.third_password_name
    optional    string    body    Updates the object that uses the authentication configuration. This parameter is used when the authentication type is third-party password authentication.
  --third_party_auth_config.third_password_update_type
    optional    string    body    Updates the authentication configuration type. This parameter is used when the authentication type is third-party password authentication. **ADD**: adding; **UPDATE**: modifying; **DELETE**: deleting
  --third_party_auth_config.update_object
    optional    string    body    Updates the object that uses the authentication configuration. This parameter is used when the authentication type is third-party SSO authentication.
  --third_party_auth_config.update_type
    optional    string    body    Updates the authentication configuration type. This parameter is used when the authentication type is third-party SSO authentication.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace UpdateAuthMethodConfig --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace UpdateAuthMethodConfig --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Workspace UpdateAuthMethodConfig --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  project_id
    string    Project ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "project_id": "0e575d8e1a00f4742f70c00589a0ebdc"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
