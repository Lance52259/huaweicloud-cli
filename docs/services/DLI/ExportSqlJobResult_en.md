# ExportSqlJobResult

This API is used to export results returned from the query using SQL statements to OBS. Only the query result of QUERY jobs can be exported.

- Service: DLI (DLI)
- API Version: v1
- Request: `POST /v1.0/{{project_id}}/jobs/{{job_id}}/export-result`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --job_id
    required    string    path    Job ID.
  --data_path
    required    string    body    ExportResult
  --data_type
    required    string    body    Storage format of exported data. Currently, only CSV is supported.
  --compress
    optional    string    body    Compression format of exported data. Currently, gzip, bzip2, and deflate are supported. The default value is **none**, indicating that data is not compressed.
  --encoding_type
    optional    string    body    Encoding format of the data to be exported. The value can be **utf-8**, **gb2312**, or **gbk**. If this parameter is not specified, the default value **utf-8** is used.
  --escape_char
    optional    string    body    user defined escape char
  --export_mode
    optional    string    body    Export mode. The value can be **ErrorIfExists** or **Overwrite**. If **export_mode** is not specified, this parameter is set to **ErrorIfExists** by default.ErrorIfExists: Ensure that the specified export directory does not exist. If the specified export directory exists, an error is reported and the export operation cannot be performed.Overwrite: If you add new files to a specific directory, existing files will be deleted.
  --limit_num
    optional    integer    body    Number of exported data records. The default value is **0**, indicating all data records are exported.
  --queue_name
    optional    string    body    Name of the queue that is specified to execute a task. If no queue is specified, the default queue is used.
  --quote_char
    optional    string    body    user defined quote char
  --with_column_header
    optional    boolean    body    Whether to export column names when exporting CSV data.
    
    If this parameter is set to **true**, the column name is exported.
    If this parameter is set to **false**, the column name is not exported.
    If this parameter is left blank, the default value **false** is used.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DLI ExportSqlJobResult --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DLI ExportSqlJobResult --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "compress": "string",
    "data_path": "s3a://obs-bucket1/path",
    "data_type": "csv",
    "encoding_type": "string",
    "escape_char": "\\\\",
    "export_mode": "Overwrite",
    "limit_num": 1000,
    "queue_name": "q1",
    "quote_char": "\\\"",
    "with_column_header": true
  },
  "path": {
    "job_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DLI ExportSqlJobResult --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  is_success
    boolean    Whether the request is successfully sent. Value true indicates that the request is successfully sent.
  job_id
    string    Job ID. This SQL statement will generate and submit a new job, and the job ID will be returned. The job ID can be used to query the job status and results.
  job_mode
    string    Job execution mode. It can be synchronous or asynchronous.
  message
    string    System prompt. If execution succeeds, the message may be left blank.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "is_success": true,
  "job_id": "6b29eb77-4c16-4e74-838a-2cf7959e9202",
  "job_mode": "string",
  "message": "import data to table t2 started"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
