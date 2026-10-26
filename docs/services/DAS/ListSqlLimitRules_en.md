# ListSqlLimitRules

This API is used to query concurrency control rules of SQL statements. Only MySQL and PostgreSQL databases are supported.

- Service: DAS (DAS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/sql-limit/rules`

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
    required    string    query    Database type
  --database_name
    optional    string    query    database name(PostgreSQL database are required)
  --limit
    optional    integer    query    Number of records to be queried. The default value is **100**. The value cannot be a negative number. The minimum value is **1** and the maximum value is **100**.
  --offset
    optional    integer    query    Offset If **offset** is set to *N*, the resource query starts from the *N*+1 piece of data. **0**, indicating that the query starts from the first piece of data. The value cannot be a negative number.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DAS ListSqlLimitRules --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS ListSqlLimitRules --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "database_name": "value",
    "datastore_type": "value",
    "limit": 1,
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DAS ListSqlLimitRules --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  sql_limit_rules.[N].id
    string    ID of the concurrency control rule of a SQL statement
  sql_limit_rules.[N].sql_type
    string    SQL statement type
  sql_limit_rules.[N].pattern
    string    Concurrency control rules
  sql_limit_rules.[N].max_concurrency
    integer    Max. number of concurrent queries
  sql_limit_rules.[N].max_waiting
    integer    Max. number of waiting to re-determine if the rule has been violated
  total_count
    integer    Total concurrency control rules of a SQL statement
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "sql_limit_rules": [
    {
      "id": "6",
      "max_concurrency": 1,
      "pattern": "select~var~where~id",
      "sql_type": "SELECT"
    },
    {
      "id": "7",
      "max_concurrency": 10,
      "pattern": "update~table01~where~id",
      "sql_type": "UPDATE"
    }
  ],
  "total_count": 2
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
