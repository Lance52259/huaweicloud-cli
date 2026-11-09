# ListSqlJobSystemDefendRules

This API is used to obtain SQL job defend rules preset in the system.

- Service: DLI (DLI)
- API Version: v1
- Request: `GET /v1/{{project_id}}/sql-defend-sys-rules`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
```

## Examples

```bash
hcloud DLI ListSqlJobSystemDefendRules --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  rules.[N].actions.[N]
    array<string>    Actions that can be performed
  rules.[N].category
    string    Rule Status Type
  rules.[N].desc
    string    Rule Description
  rules.[N].engines.[N]
    array<string>    Supported Engines
  rules.[N].no_limit
    boolean    Whether the rule has a limit value
  rules.[N].param.defaultValue
    integer    Threshold Default Value
  rules.[N].param.desc
    string    Description
  rules.[N].param.max
    integer    Upper Threshold
  rules.[N].param.min
    integer    Lower Threshold
  rules.[N].rule_id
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
      "param": "string",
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
