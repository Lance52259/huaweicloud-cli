# ParseSqlLimitRules

Generate SQL Throttling Keywords based on Original SQL. MySQL, MariaDB, and GaussDB(for MySQL) are supported.

- Service: DAS (DAS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/sql-limit/parse`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type
  --instance_id
    required    string    path    Instance ID
  --datastore_type
    required    string    body    Database type. MySQL, MariaDB, and GaussDB(for MySQL) are supported.
  --keep_operators
    required    boolean    body    Retain operators
  --original_sql
    required    string    body    Original SQL Statements
  --use_template
    required    boolean    body    Check SQL statements
```

## Examples

1. Run `hcloud DAS ParseSqlLimitRules --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS ParseSqlLimitRules --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "datastore_type": "value",
    "keep_operators": true,
    "original_sql": "value",
    "use_template": true
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DAS ParseSqlLimitRules --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  rule
    string    SQL Throttling Keywords
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "rule": "select~from~das_conn_info"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
