# SelectGroupAndStream

This API is used to query the LTS configuration of a task.

- Service: DRS (DRS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/jobs/{{job_id}}/lts-log-switch`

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
```

## Examples

```bash
hcloud DRS SelectGroupAndStream/v3 --cli-profile=profileName --project_id=value --job_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  job.log_group_id
    string    Log group ID.
  job.log_stream_id
    string    Log stream ID.
  job.lts_enabled
    boolean    Whether to enable LTS.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job": {
    "log_group_id": "dfc5d3ee-ca8d-44c6-81b0-28f6c843048b",
    "log_stream_id": "f6774c34-73c0-4808-902e-952d83f4804b",
    "lts_enabled": true
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
