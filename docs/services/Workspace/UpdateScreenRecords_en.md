# UpdateScreenRecords

Updates the full-speed screen recording upload details.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/screen-records/{{record_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --record_id
    required    string    path    UUID of a screen recording record.
  --traffic_limit_type
    required    string    body    Screen recording traffic limit type.
```

## Examples

```bash
hcloud Workspace UpdateScreenRecords --cli-profile=profileName --project_id=value --record_id=value --traffic_limit_type=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  result_code
    string    Result code.
  result_desc
    string    Result information.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result_code": "0",
  "result_desc": "SUCCESS"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
