# UpdateAuthConfig

Incrementally update a specified authentication configuration.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/auth-configs/{{auth_config_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --auth_config_id
    required    string    path    Authentication configuration ID.
  --login_captcha.enabled
    optional    boolean    body    Whether to enable the slider CAPTCHA.
  --login_captcha.trigger_threshold
    optional    integer    body    When the number of failed login attempts reaches the value of **trigger_threshold**, verification code authentication is required. This parameter is meaningless when the verification code authentication is not enabled. If it is enabled and this parameter is not specified, the default value **3** is used.
  --sms_login_enabled
    optional    boolean    body    Whether to enable SMS login.
```

## Examples

1. Run `hcloud Workspace UpdateAuthConfig --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace UpdateAuthConfig --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "login_captcha": {
      "enabled": true,
      "trigger_threshold": 1
    },
    "sms_login_enabled": true
  },
  "path": {
    "auth_config_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud Workspace UpdateAuthConfig --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  auth_config_id
    string    Authentication configuration ID.
  sms_login_enabled
    boolean    Whether to enable SMS login.
  login_captcha.enabled
    boolean    Whether to enable the slider CAPTCHA.
  login_captcha.trigger_threshold
    integer    When the number of failed login attempts reaches the value of **trigger_threshold**, verification code authentication is required. This parameter is meaningless when the verification code authentication is not enabled. If it is enabled and this parameter is not specified, the default value **3** is used.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "auth_config_id": 1234567890,
  "sms_login_enabled": true
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
