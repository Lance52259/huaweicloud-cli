# UpdateEnv

This API is used to modify an environment.

- Service: AOM (AOM)
- API Version: v3
- Request: `PUT /v1/environments/{{environment_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --environment_id
    required    string    path    Environment ID.
  --component_id
    required    string    body    ID of the component associated with the environment, which can contain up to 36 characters. Only letters and digits are allowed. This parameter is mandatory for creating an environment and optional for modifying an environment.
  --env_name
    required    string    body    Display name, which can contain 2 to 64 characters. Only letters, digits, underscores (_), hyphens (-), and periods (.) are allowed.
  --env_type
    required    string    body    Environment type. Options: DEV, TEST, PRE, and ONLINE. The value is case-insensitive.
  --os_type
    required    string    body    OS type. Options: LINUX and WINDOWS. This parameter is mandatory for creating an environment and cannot be modified.
  --description
    optional    string    body    Description which can contain up to 255 characters.
  --region
    optional    string    body    Region associated with the environment. This parameter is mandatory for creating an environment and cannot be modified.
  --register_type
    optional    string    body    Registration type. Options: API (default), SERVICE_DISCOVERY, and CONSOLE.
```

## Examples

1. Run `hcloud AOM UpdateEnv/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud AOM UpdateEnv/v3 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "component_id": "value",
    "description": "value",
    "env_name": "value",
    "env_type": "value",
    "os_type": "value",
    "region": "value",
    "register_type": "value"
  },
  "path": {
    "environment_id": "value"
  }
}
```

```bash
hcloud AOM UpdateEnv/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
