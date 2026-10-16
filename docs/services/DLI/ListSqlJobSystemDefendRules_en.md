# ListSqlJobSystemDefendRules

This API is used to obtain SQL job defend rules preset in the system.

- Service: DLI (DLI)
- API Version: v1
- Request: `GET /v1/{{project_id}}/sql-defend-sys-rules`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
```

## Examples

```bash
hcloud DLI ListSqlJobSystemDefendRules --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 201) fields:

```text
  rules
    array    Preset rule information
  rules.actions
    array    Actions that can be performed
  rules.category
    string    Rule Status Type
  rules.desc
    string    Rule Description
  rules.engines
    array    Supported Engines
  rules.no_limit
    boolean    Whether the rule has a limit value
  rules.param
    string    -
  rules.param.defaultValue
    integer    Threshold Default Value
  rules.param.desc
    string    Description
  rules.param.max
    integer    Upper Threshold
  rules.param.min
    integer    Lower Threshold
  rules.rule_id
    string    Rule type
  total_count
    integer    Total number
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "rules": [
    {
      "actions": "hint",
      "category": "static",
      "desc": "string",
      "engines": "spark",
      "no_limit": true,
      "param": {
        "defaultValue": 20,
        "desc": "string",
        "max": 120,
        "min": 20
      },
      "rule_id": "static_0001"
    }
  ],
  "total_count": 0
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
