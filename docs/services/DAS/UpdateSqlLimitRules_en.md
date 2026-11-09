# UpdateSqlLimitRules

Deleting a Concurrency Control Rule of SQL Statements. Only PostgreSQL databases are supported.

- Service: DAS (DAS)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/instances/{{instance_id}}/sql-limit/rules`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language
  --instance_id
    required    string    path    Instance ID
  --datastore_type
    required    string    body    Database type
  --sql_limit_rule.max_concurrency
    required    integer    body    Max. number of concurrent queries
  --sql_limit_rule_ids.[N]
    required    array<string>    body    ID of the concurrency control rule of a SQL statement
  --database_name
    optional    string    body    database name(PostgreSQL databases are supported)
  --sql_limit_rule.max_waiting
    optional    integer    body    Max. number of waiting to re-determine if the rule has been violated
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DAS UpdateSqlLimitRules --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS UpdateSqlLimitRules --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "database_name": "string",
    "datastore_type": "PostgreSQL",
    "sql_limit_rule": {
      "max_concurrency": 0,
      "max_waiting": 0
    },
    "sql_limit_rule_ids": [
      {}
    ]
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
hcloud DAS UpdateSqlLimitRules --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
