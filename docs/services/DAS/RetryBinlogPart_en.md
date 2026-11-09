# RetryBinlogPart

retry binlog parsing task part

- Service: DAS (DAS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/connections/{{connection_id}}/binlog-parse/retry-part`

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
    required    integer    body    Binlog parsingTask ID
  --column_list.[N].character_set_name
    optional    string    body    character set name
  --column_list.[N].column_name
    optional    string    body    column name
  --column_list.[N].data_type
    optional    string    body    data type
  --column_list.[N].primary_key
    optional    boolean    body    whether is primary key
  --db_name
    optional    string    body    Database name
  --error_id.[N]
    optional    array<string>    body    binlog parsing error ID
  --table_name
    optional    string    body    database table name
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DAS RetryBinlogPart --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS RetryBinlogPart --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "column_list": [
      {
        "character_set_name": "string",
        "column_name": "string",
        "data_type": "string",
        "primary_key": true
      }
    ],
    "db_name": "string",
    "error_id": [
      {}
    ],
    "table_name": "string",
    "task_id": 12345
  },
  "path": {
    "connection_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DAS RetryBinlogPart --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  success
    boolean    whether operation is successful
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "success": true
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
