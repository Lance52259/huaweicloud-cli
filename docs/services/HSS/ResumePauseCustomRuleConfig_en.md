# ResumePauseCustomRuleConfig

This API is used to enable or disable a custom rule.

- Service: HSS (HSS)
- API Version: v5
- Request: `POST /v5/{{project_id}}/custom/rule/config/operate`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --enable
    required    integer    body    **Definition**
    Enable/Disable
    **Constraints**
    Mandatory.
    **Range**
    - **1**: Enabled
    - **0**: disabled
    
    **Default Value**
    N/A
  --rule_id_list.[N]
    required    array<string>    body    Rule ID.
```

## Examples

1. Run `hcloud HSS ResumePauseCustomRuleConfig --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ResumePauseCustomRuleConfig --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "enable": 1,
    "rule_id_list": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud HSS ResumePauseCustomRuleConfig --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
