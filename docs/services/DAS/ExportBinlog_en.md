# ExportBinlog

export binlog parsing result to OBS bucket

- Service: DAS (DAS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/connections/{{connection_id}}/binlog-parse/export`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --connection_id
    required    string    path    Connection ID
  --bucket_name
    required    string    body    OBS bucket name
  --task_id
    required    integer    body    Binlog parsingTask ID
  --info.column_list.[N].column_name
    optional    string    body    column name
  --info.column_list.[N].column_value
    optional    string    body    column value
  --info.db_names.[N]
    optional    array<string>    body    database name list
  --info.end_time
    optional    integer    body    End time
  --info.file_names.[N]
    optional    array<string>    body    file name list
  --info.parse_double_insert
    optional    boolean    body    whether to export UPDATE statement as two INSERT statements
  --info.start_time
    optional    integer    body    Start time
  --info.tb_names.[N]
    optional    array<string>    body    table name list
  --info.type_list.[N]
    optional    array<string>    body    SQL type list (insert, update, delete, ddl)
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DAS ExportBinlog --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS ExportBinlog --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "bucket_name": "my-bucket",
    "info": {
      "column_list": [
        {
          "column_name": "string",
          "column_value": "string"
        }
      ],
      "db_names": [
        {}
      ],
      "end_time": 0,
      "file_names": [
        {}
      ],
      "parse_double_insert": true,
      "start_time": 0,
      "tb_names": [
        {}
      ],
      "type_list": [
        {}
      ]
    },
    "task_id": 1162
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
hcloud DAS ExportBinlog --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
