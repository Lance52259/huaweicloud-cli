# SwitchFullsqlSwitch

Turn on/off the full SQL switch

- Service: DAS (DAS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/fullsql/switch`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --engine_type
    optional    string    query    Engine type
  --instance_id
    optional    string    query    Instance ID
```

## Examples

```bash
hcloud DAS SwitchFullsqlSwitch --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  open_status
    integer    Switch Status
  retention_days
    integer    Retention days
  can_open
    boolean    Whether it can be turned on
  cant_open_msg
    string    The reason why it cannot be opened
  last_open_time
    number    Last open time
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "can_open": true,
  "cant_open_msg": "string",
  "last_open_time": 0,
  "open_status": 0,
  "retention_days": 0
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
