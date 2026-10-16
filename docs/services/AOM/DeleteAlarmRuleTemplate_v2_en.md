# DeleteAlarmRuleTemplate

This API is used to delete an alarm template.

- Service: AOM (AOM)
- API Version: v2
- Request: `DELETE /v4/{{project_id}}/alarm-rules-template`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --Enterprise-Project-Id
    optional    string    header    Enterprise project ID. For details, see [Obtaining an Enterprise Project ID](aom_04_0024.xml).
    - To delete instances in an enterprise project, enter the enterprise project ID.
    - If this parameter is not specified, the instances in enterprise project **0** are deleted by default.
  --alarm_rule_templates.[N]
    required    array<string>    body    Alarm template ID list.
```

## Examples

1. Run `hcloud AOM DeleteAlarmRuleTemplate/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud AOM DeleteAlarmRuleTemplate/v2 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "alarm_rule_templates": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud AOM DeleteAlarmRuleTemplate/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  resources.[N].alarm_rule_template_name
    string    Alarm template ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "error_code": "200",
  "error_message": "success",
  "resources": [
    {
      "alarm_rule_template_name": "12427*****340773893"
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "AOM.02018002",
  "error_msg": "no template to be deleted is found!",
  "trace_id": ""
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
