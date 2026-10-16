# ShowSlowLogSwitchNew

Query the slow-log switch

- Service: DAS (DAS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/slow-log/get-slow-log-switch`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID
  --engine_type
    optional    string    query    Engine type
```

## Examples

```bash
hcloud DAS ShowSlowLogSwitchNew --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  success
    boolean    success
  switch_on
    boolean    Switch Status
  retention_hours
    integer    Retention hours
  retry
    boolean    Whether need retry
  error_msg
    string    Error message
  can_open
    boolean    Whether it can be turned on
  cant_open_msg
    string    The reason why it cannot be opened
  max_time_range
    integer    The maximum viewable time range
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "can_open": true,
  "cant_open_msg": "string",
  "error_msg": "string",
  "max_time_range": 0,
  "retention_hours": 0,
  "retry": true,
  "success": true,
  "switch_on": true
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
