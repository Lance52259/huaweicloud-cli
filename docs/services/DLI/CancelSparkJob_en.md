# CancelSparkJob

This API is used to cancel a batch processing job.

- Service: DLI (DLI)
- API Version: v1
- Request: `DELETE /v2.0/{{project_id}}/batches/{{batch_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --batch_id
    required    string    path    ID of a batch processing job.
```

## Examples

```bash
hcloud DLI CancelSparkJob --cli-profile=profileName --project_id=value --batch_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  msg
    string    If the batch processing job is successfully canceled, value **deleted** is returned.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "msg": "deleted"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
