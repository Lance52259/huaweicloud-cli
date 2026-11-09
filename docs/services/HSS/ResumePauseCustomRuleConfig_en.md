# ResumePauseCustomRuleConfig

This API is used to enable or disable a custom rule.

- Service: HSS (HSS)
- API Version: v5
- Request: `POST /v5/{{project_id}}/custom/rule/config/operate`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ResumePauseCustomRuleConfig --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ResumePauseCustomRuleConfig --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "enable": 0,
    "rule_id_list": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ResumePauseCustomRuleConfig --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
