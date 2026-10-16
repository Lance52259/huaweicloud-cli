# ShowUpdateObjectSavingStatus

This API is used to obtain the progress of saving objects.

- Service: DRS (DRS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/jobs/{{job_id}}/db-objects/saving-status`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type.
  --job_id
    required    string    path    Task ID.
  --query_id
    required    string    query    ID returned by the API for saving objects.
```

## Examples

```bash
hcloud DRS ShowUpdateObjectSavingStatus/v5 --cli-profile=profileName --project_id=value --job_id=value --query_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    Query result ID.
  status
    string    Query status.
    pending: being processed.
    failed: failed.
    success: successful.
  job_id
    string    Task ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "id": "05ef2a25-a472-4144-b444-2e0a11eb5902",
  "status": "success"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DRS.10030015",
  "error_msg": "Failed to update database object"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
