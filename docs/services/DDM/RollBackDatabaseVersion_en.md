# RollBackDatabaseVersion

RollBack Database Version

- Service: DDM (DDM)
- API Version: v1
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/database-version/rollback-version`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    DDM instance ID.
```

## Examples

```bash
hcloud DDM RollBackDatabaseVersion --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 202) fields:

```text
  instance_id
    string    DDM instance ID.
  job_id
    string    Job ID
```

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "instance_id": "ec3440dfba554815b59203b0ed08d9****",
  "job_id": "8455affe-f359-4c0c-998b-3332e1edc3f2"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DBS.280001",
  "error_msg": "Parameter error."
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": {
    "description": "Error code.",
    "example": "DBS.200001",
    "type": "string"
  },
  "error_msg": {
    "description": "Error message.",
    "example": "Invalid parameter",
    "type": "string"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
