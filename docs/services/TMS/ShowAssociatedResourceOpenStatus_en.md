# ShowAssociatedResourceOpenStatus

Querying the Status of tag propagation for the Current User

- Service: TMS (TMS)
- API Version: v1
- Request: `GET /v2/tms/associated-resources/status`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
```

## Examples

```bash
hcloud TMS ShowAssociatedResourceOpenStatus --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  status
    string    status
  errors.[N].error_code
    string    error code
  errors.[N].error_msg
    string    error message
  errors.[N].setting_name
    string    Rule setting name
  errors.[N].region_id
    string    region ID
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "status": "enabled"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
