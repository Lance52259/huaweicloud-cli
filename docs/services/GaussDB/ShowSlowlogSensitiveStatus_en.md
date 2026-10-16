# ShowSlowlogSensitiveStatus

This API is used to query whether Show Original Log is enabled.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/slowlog/query`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language.
  --instance_id
    required    string    path    Instance ID.
```

## Examples

```bash
hcloud GaussDB ShowSlowlogSensitiveStatus --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  open_slow_log_switch
    boolean    Whether slow query logs are enabled.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "open_slow_log_switch": true
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
