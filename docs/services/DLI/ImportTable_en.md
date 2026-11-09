# ImportTable

This API is used to import data from a file to a DLI or OBS table. Currently, only OBS data can be imported to a DLI or OBS table.

- Service: DLI (DLI)
- API Version: v1
- Request: `POST /v1.0/{{project_id}}/jobs/import-table`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --data_path
    required    string    body    Path of the data to be imported. Currently, only OBS data can be imported, and the OBS path must start with **s3a**.
  --data_type
    required    string    body    Type of the data to be imported. Currently, data types of CSV, Parquet, ORC, JSON, and Avro are supported.
  --database_name
    required    string    body    Name of the database to which a table to be imported belongs.
  --table_name
    required    string    body    Name of the table to be imported.
  --bad_records_path
    optional    string    body    Bad records storage directory during job execution. After configuring this item, bad records are not imported into the target table.
  --conf.[N]
    optional    array<string>    body    Parameter used to define this configuration item.
  --date_format
    optional    string    body    Specified date format. The default value is **yyyy-MM-dd**. For definitions about characters in the date format, see table 3. This parameter can be specified when data of the CSV or JSON format is imported.
  --delimiter
    optional    string    body    User-defined data delimiter. The default value is a comma (,). This parameter can be specified when data of the CSV format is imported.
  --escape_char
    optional    string    body    User-defined escape character. The default value is a backslash (\). This parameter can be specified when data of the CSV format is imported.
  --overwrite
    optional    boolean    body    Whether to overwrite previous data.
  --partition_spec.{*}
    optional    object    body    Partition to which data is to be imported.
  --queue_name
    optional    string    body    Name of the queue that is specified to execute a task. If no queue is specified, the default queue is used.
  --quote_char
    optional    string    body    User-defined reference character. Double quotation marks ("\") are used by default. This parameter can be specified when data of the CSV format is imported.
  --timestamp_format
    optional    string    body    Specified time format. The default value is **yyyy-MM-dd HH:mm:ss**. For definitions about characters in the time format, see table 3. This parameter can be specified when data of the CSV or JSON format is imported.
  --with_column_header
    optional    boolean    body    Whether the first row of the imported data contains the column name, that is table header. The default value is **false**, indicating that the column name is not included. This parameter can be specified when data of the CSV format is imported.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DLI ImportTable --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DLI ImportTable --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "bad_records_path": "string",
    "conf": [
      {}
    ],
    "data_path": "s3a://home/data1/DLI/t1.csv",
    "data_type": "csv",
    "database_name": "db2",
    "date_format": "dd-yyyy-MM",
    "delimiter": ",",
    "escape_char": ",",
    "overwrite": true,
    "partition_spec": {
      "{*}": "value"
    },
    "queue_name": "queue2",
    "quote_char": ",",
    "table_name": "t2",
    "timestamp_format": "yyyy-MM-dd'T'HH:mm:ss.SSSZZ",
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
hcloud DLI ImportTable --cli-profile=profileName --cli-jsonInput=request.json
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
