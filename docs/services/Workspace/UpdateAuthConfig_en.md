# UpdateAuthConfig

Incrementally update a specified authentication configuration.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/auth-configs/{{auth_config_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace UpdateAuthConfig --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace UpdateAuthConfig --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Workspace UpdateAuthConfig --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
