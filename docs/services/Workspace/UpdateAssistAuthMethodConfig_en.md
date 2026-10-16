# UpdateAssistAuthMethodConfig

Updates the auxiliary authentication policy configuration.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/assist-auth-config/method-config`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --auth_type
    optional    string    body    Authentication type.
    OTP: OTP-assisted authentication
  --otp_config_info.app_id
    optional    string    body    Account for accessing the authentication service.
  --otp_config_info.app_secret
    optional    string    body    Password for accessing the authentication service.
  --otp_config_info.apply_objects.[N].object_id
    optional    string    body    User ID or user group ID.
  --otp_config_info.apply_objects.[N].object_name
    optional    string    body    Username or user group name.
  --otp_config_info.apply_objects.[N].object_type
    optional    string    body    Type of bound objects.
    - **USER**: user
    - **USER_GROUP**: user group
    - **ALL**: all users
  --otp_config_info.apply_rule.rule
    optional    string    body    Object to which authentication applies.
    - INTERNET: Internet access. This value can be selected when **rule_type** is set to **ACCESS_MODE**.
    - PRIVATE: private line access. This value can be selected when **rule_type** is set to **ACCESS_MODE**.
  --otp_config_info.apply_rule.rule_type
    optional    string    body    Type of the object to which authentication applies.
    - ACCESS_MODE: access type
  --otp_config_info.auth_server_access_mode
    optional    string    body    Access mode of the auxiliary authentication service.
    INTERNET: access through Internet
    DEDICATED: access through Direct Connect
    SYSTEM_DEFAULT: default access mode
  --otp_config_info.auth_url
    optional    string    body    Auxiliary authentication server address.
  --otp_config_info.cert_content
    optional    string    body    Certificate in PEM format.
  --otp_config_info.enable
    optional    boolean    body    Enabled or not.
  --otp_config_info.id
    optional    string    body    Authentication ID.
  --otp_config_info.receive_mode
    optional    string    body    Verification code receiving mode.
    VMFA: virtual MFA device
    HMFA: hardware MFA device
```

## Examples

1. Run `hcloud Workspace UpdateAssistAuthMethodConfig --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace UpdateAssistAuthMethodConfig --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "auth_type": "value",
    "otp_config_info": {
      "app_id": "value",
      "app_secret": "value",
      "apply_objects": [
        {
          "object_id": "value",
          "object_name": "value",
          "object_type": "value"
        }
      ],
      "apply_rule": {
        "rule": "value",
        "rule_type": "value"
      },
      "auth_server_access_mode": "value",
      "auth_url": "value",
      "cert_content": "value",
      "enable": true,
      "id": "value",
      "receive_mode": "value"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud Workspace UpdateAssistAuthMethodConfig --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
