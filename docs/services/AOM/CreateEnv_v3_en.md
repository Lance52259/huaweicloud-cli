# CreateEnv

This API is used to create an environment.

- Service: AOM (AOM)
- API Version: v3
- Request: `POST /v1/environments`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud AOM CreateEnv/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud AOM CreateEnv/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "component_id": "string",
    "description": "string",
    "env_name": "string",
    "env_type": "string",
    "os_type": "string",
    "region": "string",
    "register_type": "string"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud AOM CreateEnv/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
