# ShowFullSqlSample

Full Sql Sample

- Service: DAS (DAS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/full-sql-sample`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID
  --end_at
    required    integer    query    end timestamp (ms)
  --sql_template_id
    required    string    query    SQL template ID
  --start_at
    required    integer    query    start timestamp (ms)
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DAS ShowFullSqlSample --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS ShowFullSqlSample --skeleton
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
    "end_at": 1,
    "sql_template_id": "value",
    "start_at": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DAS ShowFullSqlSample --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  sample.sql
    string    SQL
  sample.sql_template_id
    string    SQL template
  sample.database
    string    Database name
  sample.client
    string    client address
  sample.user
    string    username
  sample.execute_at
    integer    execution time
  sample.query_time
    number    execution duration (ms)
  sample.lock_time
    number    lock wait time (ms)
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
