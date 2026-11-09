# UpdateAssistAuthMethodConfig

Updates the auxiliary authentication policy configuration.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/assist-auth-config/method-config`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace UpdateAssistAuthMethodConfig --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace UpdateAssistAuthMethodConfig --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "auth_type": "OTP",
    "otp_config_info": {
      "app_id": "string",
      "app_secret": "string",
      "apply_objects": [
        {
          "object_id": "string",
          "object_name": "string",
          "object_type": "USER"
        }
      ],
      "apply_rule": {
        "rule": "string",
        "rule_type": "string"
      },
      "auth_server_access_mode": "INTERNET",
      "auth_url": "string",
      "cert_content": "string",
      "enable": true,
      "id": "string",
      "receive_mode": "VMFA"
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
hcloud Workspace UpdateAssistAuthMethodConfig --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
