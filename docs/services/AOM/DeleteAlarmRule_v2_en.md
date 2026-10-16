# DeleteAlarmRule

This API is used to delete a threshold rule.

- Service: AOM (AOM)
- API Version: v2
- Request: `DELETE /v2/{{project_id}}/alarm-rules/{{alarm_rule_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --alarm_rule_id
    required    string    path    Threshold rule ID.
```

## Examples

```bash
hcloud AOM DeleteAlarmRule/v2 --cli-profile=profileName --project_id=value --alarm_rule_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  
    string    -
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```
### Error response example (HTTP 400)

```json
{
  "error_code": "AOM.02005115",
  "error_msg": "Invalid request parameter",
  "error_type": "BAD_REQUEST",
  "trace_id": ""
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
