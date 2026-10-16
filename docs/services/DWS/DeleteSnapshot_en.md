# DeleteSnapshot

This API is used to delete a specified manual snapshot.

- Service: DWS (DWS)
- API Version: v2
- Request: `DELETE /v1.0/{{project_id}}/snapshots/{{snapshot_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --snapshot_id
    required    string    path    Snapshot ID
```

## Examples

```bash
hcloud DWS DeleteSnapshot --cli-profile=profileName --project_id=value --snapshot_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 202) fields:

```text
  error_code
    string    Error code.
  error_msg
    string    Error message.
  job_id
    string    Task ID, which can be used to query task progress information.
```

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "error_code": "dws.0000",
  "error_msg": "success",
  "job_id": null
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
