# DeleteKeywordsAlarmRule

This interface is used to delete keyword alarms.

- Service: LTS (LTS)
- API Version: v2
- Request: `DELETE /v2/{{project_id}}/lts/alarms/keywords-alarm-rule/{{keywords_alarm_rule_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --keywords_alarm_rule_id
    required    string    path    Keyword alarm ruleid
```

## Examples

```bash
hcloud LTS DeleteKeywordsAlarmRule --cli-profile=profileName --project_id=value --keywords_alarm_rule_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Error response example (HTTP 500)

```json
{
  "error_code": "LTS.2002",
  "error_msg": "Failed to update alarm rule."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
