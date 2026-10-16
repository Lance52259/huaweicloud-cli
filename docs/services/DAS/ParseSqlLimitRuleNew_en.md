# ParseSqlLimitRuleNew

parse SQL throttling rule

- Service: DAS (DAS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/sql-limiting/parse-sql-limit-rule`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --engine_type
    required    string    body    database engine type
  --keep_operators
    required    boolean    body    whether to retain operator
  --original_sql
    required    string    body    original SQL statement
  --type
    required    string    body    SQL type
  --use_template
    required    boolean    body    whether to validate SQL statement
```

## Examples

1. Run `hcloud DAS ParseSqlLimitRuleNew --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS ParseSqlLimitRuleNew --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "engine_type": "value",
    "keep_operators": true,
    "original_sql": "value",
    "type": "value",
    "use_template": true
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DAS ParseSqlLimitRuleNew --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  rule
    string    SQL throttling rule
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "rule": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
