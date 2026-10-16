# ShowAssistAuthConfig

Queries auxiliary authentication configurations.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v2/{{project_id}}/assist-auth-config/method-config`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --main_auth_config_id
    optional    string    query    Primary authentication configuration ID.
```

## Examples

```bash
hcloud Workspace ShowAssistAuthConfig --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  otp_config_info.id
    string    Authentication ID.
  otp_config_info.enable
    boolean    Enabled or not.
  otp_config_info.receive_mode
    string    Verification code receiving mode.
    VMFA: virtual MFA device
    HMFA: hardware MFA device
  otp_config_info.auth_url
    string    Auxiliary authentication server address.
  otp_config_info.app_id
    string    Account for accessing the authentication service.
  otp_config_info.app_secret
    string    Password for accessing the authentication service.
  otp_config_info.auth_server_access_mode
    string    Access mode of the auxiliary authentication service.
    INTERNET: access through Internet
    DEDICATED: access through Direct Connect
    SYSTEM_DEFAULT: default access mode
  otp_config_info.cert_content
    string    Certificate in PEM format.
  otp_config_info.apply_rule.rule_type
    string    Type of the object to which authentication applies.
    - ACCESS_MODE: access type
  otp_config_info.apply_rule.rule
    string    Object to which authentication applies.
    - INTERNET: Internet access. This value can be selected when **rule_type** is set to **ACCESS_MODE**.
    - PRIVATE: private line access. This value can be selected when **rule_type** is set to **ACCESS_MODE**.
  otp_config_info.apply_objects.[N].object_type
    string    Type of bound objects.
    - **USER**: user
    - **USER_GROUP**: user group
    - **ALL**: all users
  otp_config_info.apply_objects.[N].object_id
    string    User ID or user group ID.
  otp_config_info.apply_objects.[N].object_name
    string    Username or user group name.
  main_auth_config_id
    string    Primary authentication configuration ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "otp_config_info": {
    "enable": true,
    "receive_mode": "VMFA"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
