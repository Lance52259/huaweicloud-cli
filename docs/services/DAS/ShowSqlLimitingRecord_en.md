# ShowSqlLimitingRecord

get SQL throttling records

- Service: DAS (DAS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/sql-limiting/get-sql-limiting-record`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID
  --engine_type
    required    string    query    database engine type
  --cur_page
    optional    string    query    Page number
  --db_name
    optional    string    query    Database name
  --node_id
    optional    string    query    Node ID
  --per_page
    optional    string    query    Number of records per page
  --query_id
    optional    string    query    query ID
  --sql_type
    optional    string    query    SQL type
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DAS ShowSqlLimitingRecord --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS ShowSqlLimitingRecord --skeleton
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
    "cur_page": "value",
    "db_name": "value",
    "engine_type": "value",
    "node_id": "value",
    "per_page": "value",
    "query_id": "value",
    "sql_type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DAS ShowSqlLimitingRecord --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  sql_limiting_record_list.[N].item_id
    string    SQL throttling rule ID
  sql_limiting_record_list.[N].type
    string    SQL type
  sql_limiting_record_list.[N].key_str
    string    throttling rule
  sql_limiting_record_list.[N].max_connection
    string    maximum concurrency
  sql_limiting_record_list.[N].max_waiting
    string    maximum wait time
  sql_limiting_record_list.[N].cur_connection
    integer    current concurrency
  sql_limiting_record_list.[N].cur_reject
    integer    current interception count
  sql_limiting_record_list.[N].total_reject
    integer    total interception count
  sql_limiting_record_list.[N].create_at
    string    Creation time
  sql_limiting_record_list.[N].query_id
    string    PostgreSQL throttling statement unique identifier after normalization
  total
    integer    Total SQL throttling rules
  can_show_limit_count
    boolean    whether instance supports displaying throttling trigger count
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
