# UpdateSqlLimitRules

Deleting a Concurrency Control Rule of SQL Statements. Only PostgreSQL databases are supported.

- Service: DAS (DAS)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/instances/{{instance_id}}/sql-limit/rules`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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

1. Run `hcloud DAS UpdateSqlLimitRules --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS UpdateSqlLimitRules --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "database_name": "value",
    "datastore_type": "value",
    "sql_limit_rule": {
      "max_concurrency": 1,
      "max_waiting": 1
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

```bash
hcloud DAS UpdateSqlLimitRules --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
