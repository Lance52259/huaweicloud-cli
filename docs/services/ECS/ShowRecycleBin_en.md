# ShowRecycleBin

Query recycle bin configuration

- Service: ECS (ECS)
- API Version: v2
- Request: `GET /v1/{{project_id}}/recycle-bin`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
```

## Examples

```bash
hcloud ECS ShowRecycleBin --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  project_id
    string    Project ID
  switch
    string    Recycle Bin Configuration Switch
  policy.recycle_threshold_day
    integer    How long can a created VM enter the recycle bin
  policy.retention_hour
    integer    How long will the VM be deleted after it enters the recycle bin
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "policy": {
    "recycle_threshold_day": 0,
    "retention_hour": 0
  },
  "project_id": "string",
  "switch": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
