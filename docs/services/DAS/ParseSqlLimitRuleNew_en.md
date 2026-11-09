# ParseSqlLimitRuleNew

parse SQL throttling rule

- Service: DAS (DAS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/sql-limiting/parse-sql-limit-rule`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DAS ParseSqlLimitRuleNew --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS ParseSqlLimitRuleNew --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "engine_type": "mysql",
    "keep_operators": false,
    "original_sql": "SELECT * FROM users WHERE id = 1",
    "type": "SELECT",
    "use_template": true
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DAS ParseSqlLimitRuleNew --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
