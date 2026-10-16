# CreateSqlLimitRules

This API is used to add a concurrency control rule of SQL statements. Only MySQL and PostgreSQL databases are supported.
Restrictions:
1. Take select~a as an example. "select" and "a" are the two keywords contained in the concurrency control rule. The keywords are separated by a tilde (~). In this example, to trigger this concurrency rule, keywords select and a must be contained in the SQL command.

2. If a SQL statement matches multiple concurrency control rules, only the most recently added rule is applied.
3. Keywords in a concurrency control rule are sorted in a specific order, and the system will match them from first to last. For example, if one rule contains the keyword a~and~b, the system only matches xxx a>1 and b>2.
4. Generated keywords may be case-sensitive. Execute **"show variables like 'rds_sqlfilter_case_sensitive'** or go to the parameter setting page for specifying case-sensitivity.
5. Concurrency control rules can only be added for primary instances.
6. System catalogs are not restricted, queries which involve data are not restricted, and the root account is not restricted in specific versions.

- Service: DAS (DAS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/sql-limit/rules`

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
  --sql_limit_rules.[N].max_concurrency
    required    integer    body    Max. number of concurrent queries
  --sql_limit_rules.[N].pattern
    required    string    body    Concurrency control rules of a SQL statement. Take select~a as an example. "select" and  "a" are the two keywords contained in the concurrency control rule. The keywords are separated by a tilde (~). In this example, to trigger this concurrency rule, keywords select and a must be contained in the SQL command.
  --sql_limit_rules.[N].sql_type
    required    string    body    SQL statement type
  --database_name
    optional    string    body    database name(PostgreSQL databases are supported)
  --sql_limit_rules.[N].his_sql_limit_switch
    optional    boolean    body    Historical SQL flow control switch.
    This switch takes effect only for the current SQL traffic limiting rule.
    If this function is enabled, existing sessions that match the SQL traffic limiting rule are killed.
  --sql_limit_rules.[N].max_waiting
    optional    integer    body    Max. number of waiting to re-determine if the rule has been violated
```

## Examples

1. Run `hcloud DAS CreateSqlLimitRules --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS CreateSqlLimitRules --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "database_name": "value",
    "datastore_type": "value",
    "sql_limit_rules": [
      {
        "his_sql_limit_switch": true,
        "max_concurrency": 1,
        "max_waiting": 1,
        "pattern": "value",
        "sql_type": "value"
      }
    ]
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DAS CreateSqlLimitRules --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
