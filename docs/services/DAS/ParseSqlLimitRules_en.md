# ParseSqlLimitRules

Generate SQL Throttling Keywords based on Original SQL. MySQL, MariaDB, and GaussDB(for MySQL) are supported.

- Service: DAS (DAS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/sql-limit/parse`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DAS ParseSqlLimitRules --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS ParseSqlLimitRules --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "datastore_type": "MySQL",
    "keep_operators": true,
    "original_sql": "string",
    "use_template": true
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DAS ParseSqlLimitRules --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
