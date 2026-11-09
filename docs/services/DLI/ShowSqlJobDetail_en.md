# ShowSqlJobDetail

This API is used to query details about jobs, including databasename, tablename, file size, and export mode.

- Service: DLI (DLI)
- API Version: v1
- Request: `GET /v1.0/{{project_id}}/jobs/{{job_id}}/detail`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --job_id
    required    string    path    Job ID.
```

## Examples

```bash
hcloud DLI ShowSqlJobDetail --cli-profile=profileName --project_id=value --job_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  compress
    string    Compression mode specified in the export job.
  data_path
    string    Path to imported or exported files.
  data_type
    string    Type of data to be imported or exported. Currently, only CSV is supported.
  database_name
    string    Name of the database where the target table resides. **database_name** is valid only for jobs of the IMPORT and EXPORT types.
  date_format
    string    Date format of the table specified in the import job.
  delimiter
    string    User-defined data delimiter set in the import job.
  duration
    integer    Job running duration (unit: millisecond).
  escape_char
    string    User-defined escape character set in the import job.
  export_mode
    string    Specified export mode during data export and query result saving.
  is_success
    boolean    Whether the request is executed. Value **true** indicates that the request is successfully executed.
  job_id
    string    Job ID
  message
    string    System prompt. If execution succeeds, the message may be left blank.
  owner
    string    User who submits a job.
  quote_char
    string    User-defined quotation character set in the import job.
  start_time
    integer    Time when a job is started. The timestamp is expressed in milliseconds.
  table_name
    string    Name of the target table. **table_name** is valid only for jobs of the IMPORT and EXPORT types.
  tags.[N].key
    string    Key
  tags.[N].value
    string    Value
  timestamp_format
    string    Time format specified in the import job.
  with_column_header
    boolean    In an import job, whether the data to be imported contains the column name.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_path": "s3a://DLI/computeCharging/test.csv",
  "data_type": "csv",
  "database_name": "iam_exist",
  "date_format": "yyyy-MM-dd",
  "delimiter": ",",
  "duration": 1623,
  "escape_char": "\\",
  "is_success": true,
  "job_id": "a85d7298-ecef-47f9-bb31-499d2099d112",
  "message": "",
  "owner": "iam_exist",
  "quote_char": "\"",
  "start_time": 1517385246111,
  "table_name": "DLI_table20",
  "timestamp_format": "yyyy-MM-dd HH:mm:ss",
  "with_column_header": false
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
