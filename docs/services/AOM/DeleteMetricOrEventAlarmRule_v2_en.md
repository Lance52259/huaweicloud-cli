# DeleteMetricOrEventAlarmRule

This API is used to delete AOM 2.0 metric or event alarm rules.

- Service: AOM (AOM)
- API Version: v2
- Request: `DELETE /v4/{{project_id}}/alarm-rules`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --alarm_rules.[N]
    required    array<string>    body    Alarm rule name list.
```

## Examples

1. Run `hcloud AOM DeleteMetricOrEventAlarmRule/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud AOM DeleteMetricOrEventAlarmRule/v2 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "alarm_rules": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud AOM DeleteMetricOrEventAlarmRule/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  error_code
    string    Error code.
  error_message
    string    Error message.
  resources.[N].alarm_rule_name
    string    Alarm rule name.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "error_code": "200",
  "error_message": "success",
  "resources": [
    {
      "alarm_rule_name": "aom_alarm_rule"
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "AOM.02024016",
  "error_msg": "delete alarm rule name is empty",
  "trace_id": ""
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "APM.00000500",
  "error_msg": "Internal Server Error",
  "trace_id": ""
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
