# ShowSqlExecutionPlan

This API is used to query a SQL execution plan.
Only MySQL DB instances are supported.

- Service: DAS (DAS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/sql/explain`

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
  --database
    required    string    query    Database name
  --db_user_id
    required    string    query    Database user ID, that is, ID of a connection established between the database account and the database. A database user ID is created by calling the API in 4.2.1 Registering a Database User.
  --sql
    required    string    query    SQL statement
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DAS ShowSqlExecutionPlan --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS ShowSqlExecutionPlan --skeleton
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
    "database": "value",
    "db_user_id": "value",
    "sql": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DAS ShowSqlExecutionPlan --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  execution_plans.[N].id
    string    id
  execution_plans.[N].select_type
    string    Type of the SELECT statement
  execution_plans.[N].table
    string    Database table
  execution_plans.[N].partitions
    string    Partitions from which records would be matched by the query
  execution_plans.[N].type
    string    Access type
  execution_plans.[N].possible_keys
    string    Keys (index) that can be used
  execution_plans.[N].key
    string    Key (index) that is used
  execution_plans.[N].key_len
    string    Length of the key that is used
  execution_plans.[N].ref
    string    Column or constant used along with the key to select rows
  execution_plans.[N].rows
    string    Number of rows that MySQL considers it must check when executing a query
  execution_plans.[N].filtered
    string    Estimated percentage of table rows that are filtered by the table condition
  execution_plans.[N].extra
    string    Other information
  error_message
    string    Error message displayed if the SQL statement execution fails
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "execution_plans": [
    {
      "extra": "No tables used",
      "filtered": "",
      "id": "1",
      "key": "",
      "key_len": "",
      "partitions": "",
      "possible_keys": "",
      "ref": "",
      "rows": "",
      "select_type": "SIMPLE",
      "table": "",
      "type": ""
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
