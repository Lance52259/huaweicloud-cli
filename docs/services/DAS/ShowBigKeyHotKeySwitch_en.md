# ShowBigKeyHotKeySwitch

Query the big key and hot key historical data collection switch status, data retention period, and whether it can be enabled for a GeminiDB Redis instance. Only GeminiDB Redis engine with kernel version ≥5.0.7.20 is supported.

- Service: DAS (DAS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/big-key-hot-key/switch`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language
  --instance_id
    required    string    path    Instance ID
```

## Examples

```bash
hcloud DAS ShowBigKeyHotKeySwitch --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  success
    boolean    Whether the request is successful
  error_code
    string    Error code, empty when request succeeds
  error_msg
    string    Error description, empty when request succeeds
  data.open_status
    integer    Switch status. 0-disabled, 1-enabled
  data.retention_hours
    integer    Data retention hours
  data.can_open
    boolean    Whether it can be enabled
  data.cant_open_msg
    string    Reason why it cannot be enabled (e.g. kernel version not met)
  data.last_open_time
    integer    Last enable time (millisecond timestamp)
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": {
    "can_open": true,
    "cant_open_msg": null,
    "last_open_time": 1726284772135,
    "open_status": 1,
    "retention_hours": 168
  },
  "error_code": null,
  "error_msg": null,
  "success": true
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
