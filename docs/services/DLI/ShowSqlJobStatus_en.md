# ShowSqlJobStatus

This API is used to query the status of a submitted job.

- Service: DLI (DLI)
- API Version: v1
- Request: `GET /v1.0/{{project_id}}/jobs/{{job_id}}/status`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --job_id
    required    string    path    Parameter explanation: Job ID Example: 6d2146a-c2d5-41bd-8ca0-ca9694ada992
    Constraints and limitations: not have
    Value range: not have
    Default value: not have
```

## Examples

```bash
hcloud DLI ShowSqlJobStatus --cli-profile=profileName --project_id=value --job_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  bad_row_count
    integer    Parameter explanation: The number of error records scanned during the execution of the Insert job Example: 666
    Constraints and limitations: not have
    Value range: Integer greater than or equal to 0
    Default value: not have
  database_name
    string    Parameter explanation: Record the database name where the table it operates on is located. Only jobs of type Import and Export have the 'datastabase-name' attribute Example: DB2
    Constraints and limitations: not have
    Value range: not have
    Default value: not have
  detail
    string    Parameter explanation: JSON string of relevant column information for SQL query Example: { \ "type \": \ "struct \", \ "fields \": "[ { \ "name \": \ "name \", \ "type \": \ "string \", \ "nullitable \": true, \ "metadata \": { } }, { \ "name \": \ "age \", \ "type \": \ "integer \", \ "nullitable \": true, \ "metadata \": { } ]"
                                                                                                                                                                                                                                                          
    Constraints and limitations: Compliant with JSON format
    Value range: not have
    Default value: not have
  duration
    integer    Parameter explanation: Duration of homework execution, in milliseconds Example: 1000
    Constraints and limitations: not have
    Value range: Integer greater than or equal to 0
    Default value: not have
  execution_details_path
    string    Parameter explanation: Query the OBS path of the job execution plan Example: obs://bucketName/jobs/execution_details/011c99a26ae84a1bb963a75e7637d3fd/2023/11/10/229b23ad-5033-40ed-ad70-fda900f2f04e
    Constraints and limitations: Compliant with OBS path format, obs://*
    Value range: not have
    Default value: not have
  input_row_count
    integer    Parameter explanation: The number of records scanned during the execution of the Insert job Example: 66
    Constraints and limitations: not have
    Value range: Integer greater than or equal to 0
    Default value: not have
  input_size
    integer    Parameter explanation: Size of scanned files during homework execution Example: 5
    Constraints and limitations: not have
    Value range: Integer greater than or equal to 0
    Default value: not have
  is_success
    boolean    Parameter explanation: Whether the execution of the request was successful. True indicates successful execution of the request Example: true
    Constraints and limitations: not have
    Value range: true、false
    Default value: not have
  job_id
    string    Parameter explanation: Job ID Example: 6d2146a-c2d5-41bd-8ca0-ca9694ada992
    Constraints and limitations: not have
    Value range: any string
    Default value: not have
  job_mode
    string    Parameter explanation: Job execution method Example: Asynchronous
    Constraints and limitations: not have
    Value range: async sync
    Default value: not have
  job_type
    string    Parameter explanation: job_type Example: Specify the type of job to query, including DDL、DCL、IMPORT、EXPORT、QUERY、INSERT、DATA_MIGRATION、UPDATE、DELETE、RESTART_QUEUE、SCALE_QUEUE， To query all types of jobs, pass in ALL.
    Constraints and limitations: not have
    Value range: DDL、DCL、IMPORT、EXPORT、QUERY、INSERT、DATA_MIGRATION、UPDATE、DELETE、RESTART_QUEUE、SCALE_QUEUE、ALL
    Default value: not have
  message
    string    Parameter explanation: System prompt message, when executed successfully, the message may be empty Example: message
    Constraints and limitations: not have
    Value range: not have
    Default value: not have
  owner
    string    Parameter explanation: Users who submit assignments Example: ei_dlics_d00352431
    Constraints and limitations: not have
    Value range: not have
    Default value: not have
  queue_name
    string    Parameter explanation: Queue for homework submission Example: dli_sql
    Constraints and limitations: not have
    Value range: not have
    Default value: not have
  result_count
    integer    Parameter explanation: The total number of results returned by the current job or the total number of results inserted by the insert job Example: 55
    Constraints and limitations: not have
    Value range: Integer greater than or equal to 0
    Default value: not have
  result_format
    string    Parameter explanation: Query result format Example: CSV
    Constraints and limitations: not have
    Value range: csv
    Default value: not have
  result_path
    string    Parameter explanation: Query result OBS path Example: obs://bucketName/jobs/result/011c99a26ae84a1bb963a75e7637d3fd/2023/11/10/229b23ad-5033-40ed-ad70-fda900f2f04e
    Constraints and limitations: Compliant with OBS path format, obs://*
    Value range: not have
    Default value: not have
  start_time
    integer    Parameter explanation: The start time of the homework. It is a timestamp in milliseconds Example: 1502349803729
    Constraints and limitations: not have
    Value range: Integer greater than or equal to 0
    Default value: not have
  statement
    string    Parameter explanation: SQL statements for homework execution Example: select * from t_json_002
    Constraints and limitations: Compliant with SQL format
    Value range: not have
    Default value: not have
  status
    string    Parameter explanation: The current status of this assignment Example: CANCELLED
    Constraints and limitations: not have
    Value range: LAUNCHING RUNNING FINISHED FAILED CANCELLED
    Default value: not have
  table_name
    string    Parameter explanation: Record the table name of its operation. Only jobs of type Import and Export have the 'tablename' attribute Example: t2
    Constraints and limitations: not have
    Value range: not have
    Default value: not have
  tags
    array    Job label.
  tags.key
    string    Key
  tags.value
    string    Value
  user_conf
    string    Parameter explanation: SQL configuration parameter information JSON string Example: { \ "type \": \ "struct \", \ "fields \": "[ { \ "name \": \ "name \", \ "type \": \ "string \", \ "nullitable \": true, \ "metadata \": { } }, { \ "name \": \ "age \", \ "type \": \ "integer \", \ "nullitable \": true, \ "metadata \": { } ]"
                                                                                                                                                                                                                                                          
    Constraints and limitations: Compliant with JSON format
    Value range: not have
    Default value: not have
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "bad_row_count": 666,
  "database_name": "db2",
  "detail": "{\\\"type\\\":\\\"struct\\\",\\\"fields\\\":[{\\\"name\\\":\\\"name\\\",\\\"type\\\":\\\"string\\\",\\\"nullable\\\":true,\\\"metadata\\\":{}},{\\\"name\\\":\\\"age\\\",\\\"type\\\":\\\"integer\\\",\\\"nullable\\\":true,\\\"metadata\\\":{}}]}",
  "duration": 1000,
  "execution_details_path": "obs://bucketName/jobs/execution_details/011c99a26ae84a1bb963a75e7637d3fd/2023/11/10/229b23ad-5033-40ed-ad70-fda900f2f04e",
  "input_row_count": 66,
  "input_size": 5,
  "is_success": true,
  "job_id": "6d2146a0-c2d5-41bd-8ca0-ca9694ada992",
  "job_mode": "async",
  "job_type": "QUERY",
  "message": "message",
  "owner": "ei_dlics_d00352431",
  "queue_name": "ci",
  "result_count": 55,
  "result_format": "csv",
  "result_path": "obs://bucketName/jobs/result/011c99a26ae84a1bb963a75e7637d3fd/2023/11/10/229b23ad-5033-40ed-ad70-fda900f2f04e",
  "start_time": 1502349803729,
  "statement": "select * from t_json_002",
  "status": "CANCELLED",
  "table_name": "t2",
  "tags": [
    {
      "key": "string",
      "value": "string"
    }
  ],
  "user_conf": "{\\\"dli.jobs.sql.result.path\\\":\\\"luxorfs://computeEngine/scheme/dli_2/authority/dli-ce-062b849f9480d2601f6ec004f9a984fe/computeEngine/a2133736-e304-4b45-a910-8b5811119cdf\\\"}"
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
