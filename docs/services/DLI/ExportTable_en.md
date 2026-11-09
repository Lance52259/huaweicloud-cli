# ExportTable

This API is used to export results returned from the query using SQL statements to OBS. Only the query result of QUERY jobs can be exported.

- Service: DLI (DLI)
- API Version: v1
- Request: `POST /v1.0/{{project_id}}/jobs/export-table`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --compress
    required    string    body    Compression format of the data to be exported. Currently, the gzip, bzip2, and deflate compression formats are supported. If you do not want to compress the file, enter **none**.
  --data_path
    required    string    body    Path for storing the exported data (currently, data can be stored on an OBS path starting with **s3a**). If **export_mode** is set to **errorifexists**, the OBS path cannot contain folders, for example, the **test** folder in the sample request.
  --data_type
    required    string    body    Type of data to be exported. Currently, only CSV is supported.
  --database_name
    required    string    body    Name of the database where the table from which data is exported is located.
  --table_name
    required    string    body    Name of a table from which data is exported.
  --export_mode
    optional    string    body    Export mode. The value can be **ErrorIfExists** or **Overwrite**. If **export_mode** is not specified, this parameter is set to **ErrorIfExists** by default.ErrorIfExists: Ensure that the specified export directory does not exist. If the specified export directory exists, an error is reported and the export operation cannot be performed.Overwrite: If you add new files to a specific directory, existing files will be deleted.
  --queue_name
    optional    string    body    Name of the queue that is specified to execute a task. If no queue is specified, the default queue is used.
  --with_column_header
    optional    boolean    body    Whether to export column names when exporting CSV data.
    
    If this parameter is set to **true**, the column name is exported.
    If this parameter is set to **false**, the column name is not exported.
    If this parameter is left blank, the default value **false** is used.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DLI ExportTable --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DLI ExportTable --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "compress": "gzip",
    "data_path": "s3a://home/data1/DLI/test",
    "data_type": "cvs",
    "database_name": "db2",
    "export_mode": "Overwrite",
    "queue_name": "queue1",
    "table_name": "day1.cvs",
    "with_column_header": true
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DLI ExportTable --cli-profile=profileName --cli-jsonInput=request.json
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
