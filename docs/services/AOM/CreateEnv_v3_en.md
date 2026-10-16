# CreateEnv

This API is used to create an environment.

- Service: AOM (AOM)
- API Version: v3
- Request: `POST /v1/environments`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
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

1. Run `hcloud AOM CreateEnv/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud AOM CreateEnv/v3 --skeleton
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
  }
}
```

```bash
hcloud AOM CreateEnv/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    Object ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "id": "530312e8bd7c4674b0af6d4beb2e23c6"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
