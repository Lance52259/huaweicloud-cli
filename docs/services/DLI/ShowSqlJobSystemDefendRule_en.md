# ShowSqlJobSystemDefendRule

This API is used to obtain SQL job defend rule preset in the system.

- Service: DLI (DLI)
- API Version: v1
- Request: `GET /v1/{{project_id}}/sql-defend-sys-rules/{{rule_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --rule_id
    required    string    path    Unique ID of defend rule.
```

## Examples

```bash
hcloud DLI ShowSqlJobSystemDefendRule --cli-profile=profileName --project_id=value --rule_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 201) fields:

```text
  actions
    array    Actions that can be performed
  category
    string    Rule Status Type
  desc
    string    Rule Description
  engines
    array    Supported Engines
  no_limit
    boolean    Whether the rule has a limit value
  param
    string    -
  param.defaultValue
    integer    Threshold Default Value
  param.desc
    string    Description
  param.max
    integer    Upper Threshold
  param.min
    integer    Lower Threshold
  rule_id
    string    Rule type
```

## Output Examples

### Successful response example (HTTP 201)

```json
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
