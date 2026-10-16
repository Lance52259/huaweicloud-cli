# UpdateAlarmRuleStatus

Changing the status of an alarm rule

- Service: LTS (LTS)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/lts/alarms/status`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --alarm_rule_id
    required    string    body    Alarm rule ID.
  --status
    required    string    body    Status (RUNNING/STOPPING)
  --type
    required    string    body    type
```

## Examples

```bash
hcloud LTS UpdateAlarmRuleStatus --cli-profile=profileName --project_id=value --alarm_rule_id=value --status=value --type=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
