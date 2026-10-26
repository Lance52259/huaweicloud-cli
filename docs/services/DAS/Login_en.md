# Login

Login

- Service: DAS (DAS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/login`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID
```

## Examples

```bash
hcloud DAS Login --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  connection_id
    string    Connection ID
  instance_name
    string    instance name
  instance_id
    string    Instance ID
  login_user
    string    login name
  database_name
    string    logged in database name
  engine_type
    string    Engine type
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "connection_id": "string",
  "database_name": "string",
  "engine_type": "string",
  "instance_id": "string",
  "instance_name": "string",
  "login_user": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
