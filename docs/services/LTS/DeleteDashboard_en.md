# DeleteDashboard

Deleting a Dashboard

- Service: LTS (LTS)
- API Version: v2
- Request: `DELETE /v2/{{project_id}}/dashboard`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --id
    required    string    query    Dashboard ID
  --is_delete_charts
    required    boolean    query    delete the chart Whether or not
```

## Examples

```bash
hcloud LTS DeleteDashboard --cli-profile=profileName --project_id=value --id=value --is_delete_charts=true
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": "success"
}
```
### Error response example (HTTP 400)

```json
{
  "message": {
    "code": "LTS.0731",
    "details": "dashboard not exist"
  }
}
```
### Error response example (HTTP 500)

```json
{
  "message": {
    "code": "LTS.0203",
    "details": "Internal Server Error"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
