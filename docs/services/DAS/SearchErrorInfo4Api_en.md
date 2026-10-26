# SearchErrorInfo4Api

View binlog parsing Error message

- Service: DAS (DAS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/connections/{{connection_id}}/binlog-parse/search-error-info`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --connection_id
    required    string    path    Connection ID
  --task_id
    required    integer    query    Parsing task ID
  --db_name
    optional    string    query    Database name
  --file_name
    optional    string    query    File name
  --table_name
    optional    string    query    Table name
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DAS SearchErrorInfo4Api --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS SearchErrorInfo4Api --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "connection_id": "value",
    "project_id": "value"
  },
  "query": {
    "db_name": "value",
    "file_name": "value",
    "table_name": "value",
    "task_id": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DAS SearchErrorInfo4Api --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Total count
  error_trans_infos.[N].id
    integer    Parsing task ID
  error_trans_infos.[N].file_name
    string    File name
  error_trans_infos.[N].object_key
    string    Object key
  error_trans_infos.[N].begin_position
    integer    Parsing start position
  error_trans_infos.[N].end_position
    integer    Parsing End position
  error_trans_infos.[N].db_name
    string    Database name
  error_trans_infos.[N].tb_name
    string    Table name
  error_trans_infos.[N].create_time
    string    Task creation time, in milliseconds
  error_trans_infos.[N].error_msg
    string    Error message
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
