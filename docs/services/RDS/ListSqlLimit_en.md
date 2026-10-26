# ListSqlLimit

Querying the SQL Flow Control List

- Service: RDS (RDS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/sql-limit`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID
  --db_name
    required    string    query    Name of the database.
  --limit
    optional    integer    query    Number of query records. The default value is 10. The value cannot be a negative number. The minimum value is 1 and the maximum value is 100.
  --offset
    optional    integer    query    Index position and offset. The query starts after the offset of the first data record. The default value is 0. (If the offset is 0, the query starts from the first data record.) The value must be a number and cannot be a negative number.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud RDS ListSqlLimit --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RDS ListSqlLimit --skeleton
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
    "db_name": "value",
    "limit": 1,
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud RDS ListSqlLimit --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 2,
  "sql_limit_objects": [
    {
      "id": "3",
      "is_effective": false,
      "max_concurrency": 10,
      "max_waiting": 10,
      "query_id": "1147616880456321454",
      "query_string": "select 1;",
      "search_path": "public"
    },
    {
      "id": "4",
      "is_effective": false,
      "max_concurrency": 10,
      "max_waiting": 10,
      "query_id": "-7472493489976133824",
      "query_string": "select * from pg_type;",
      "search_path": "public"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
