# ListSqlJobs

This API is used to query information about all jobs in the current project.

- Service: DLI (DLI)
- API Version: v1
- Request: `GET /v1.0/{{project_id}}/jobs`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --current-page
    optional    integer    query    Parameter explanation: The current page number defaults to the first page Example: 55
    Constraints and limitations: not have
    Value range: Integer greater than 1
    Default value: one
  --db_name
    optional    string    query    Parameter explanation: Database Name Example: UQuery
    Constraints and limitations: Length less than or equal to 16
    Value range: not have
    Default value: not have
  --end
    optional    integer    query    Parameter explanation: Used to query jobs that start before that time point. The time format is Unix timestamp, in milliseconds Example: 156789546456
    Constraints and limitations: not have
    Value range: Integer greater than or equal to 0
    Default value: not have
  --engine-type
    optional    string    query    Parameter explanation: Engine type. Support configuring Spark engine or HetuEngine engine Example: spark
    Constraints and limitations: not have
    Value range: spark,hetuEngine
    Default value: not have
  --job-id
    optional    string    query    Parameter explanation: Assignment ID Example: bac76d9b-2891-4c50-a920-b98d8634fd0f
    Constraints and limitations: not have
    Value range: not have
    Default value: not have
  --job-status
    optional    string    query    Parameter explanation: Specify the job status for the query Example: FINISHED
    Constraints and limitations: Length less than or equal to 16
    Value range: LAUNCHING RUNNING FAILED CANCELLED COMPUTED SUSPENDED ACTIVE DELETED CREATING FINISHED SCALING
    Default value: not have
  --job-type
    optional    string    query    Parameter explanation: Specify the type of homework to be queried, including DDL、DCL、IMPORT、EXPORT、QUERY、INSERT、DATA_MIGRATION、UPDATE、DELETE、RESTART_QUEUE、SCALE_QUEUE， To query all types of jobs, pass in ALL. Example: QUERY
    Constraints and limitations: not have
    Value range: DDL、DCL、IMPORT、EXPORT、QUERY、INSERT、DATA_MIGRATION、UPDATE、DELETE、RESTART_QUEUE、SCALE_QUEUE、ALL
    Default value: not have
  --job_types
    optional    array<string>    query    Parameter explanation: Specify a list of task types for the query, with optional values including DDL, DCL, PORT, EXPORT, Query, INSERT, UPDATE, and DELETE. Example: QUERY
    Constraints and limitations: not have
    Value range: DDL、DCL、IMPORT、EXPORT、QUERY、INSERT、DATA_MIGRATION、UPDATE、DELETE、RESTART_QUEUE、SCALE_QUEUE、ALL
    Default value: not have
  --order
    optional    string    query    description: >- Parameter explanation: Specify the sorting method for jobs Example: duration_desc
    Constraints and limitations: not have
    Value range: start_time_desc (job submission time in descending order) start_time_asc (job submission time in ascending order) duration_desc (descending order of job runtime) duration_asc (ascending order of job runtime)
    Default value: start_time_desc
  --owner
    optional    string    query    Parameter explanation: User name for submitting homework Example: ei_dlics_d00352431
    Constraints and limitations: not have
    Value range: not have
    Default value: not have
  --page-size
    optional    integer    query    Parameter explanation: Maximum number of jobs displayed per page Example: 5
    Constraints and limitations: not have
    Value range: [1, 100]
    Default value: 50
  --queue_name
    optional    string    query    Parameter explanation: Specify queue_name as the job filtering condition to query jobs running on the specified queue Example: q1
    Constraints and limitations: Match the regular expression ^(?!_)(?![0-9]+$)[A-Za-z0-9_]*$ with a string length in the range of [1,128]
    Value range: not have
    Default value: not have
  --sql_pattern
    optional    string    query    Parameter explanation: Specify SQL fragments as job filtering criteria, case insensitive Example: *?
    Constraints and limitations: A string with a length within the range of [0, 1024]
    Value range: not have
    Default value: not have
  --start
    optional    integer    query    Parameter explanation: Used to query jobs that start after that time point. The time format is Unix timestamp, in milliseconds Example: 156456784655
    Constraints and limitations: not have
    Value range: Integer greater than or equal to 1
    Default value: not have
  --table_name
    optional    string    query    Parameter explanation: Record the table name of its operation. Only jobs of type Import and Export have the 'tablename' attribute Example: CS_JOB
    Constraints and limitations: not have
    Value range: not have
    Default value: not have
  --tags
    optional    string    query    Parameter explanation: Specify homework labels as filtering criteria, supporting multi label filtering. The format is "key=value", for example: GET/v1.0/{project_id}/jobs? tags=k1%3Dv1， '=' needs to be escaped as'% 3D ',' k1 'is the label key, and' v1 'is the label value Example: key=value
    Constraints and limitations: A string in the format of 'key=value'
    Value range: not have
    Default value: not have
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DLI ListSqlJobs --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DLI ListSqlJobs --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "current-page": 1,
    "db_name": "value",
    "end": 1,
    "engine-type": "value",
    "job-id": "value",
    "job-status": "value",
    "job-type": "value",
    "job_types": [
      "value1"
    ],
    "order": "value",
    "owner": "value",
    "page-size": 1,
    "queue_name": "value",
    "sql_pattern": "value",
    "start": 1,
    "table_name": "value",
    "tags": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DLI ListSqlJobs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  is_success
    boolean    Parameter explanation: Is the request sent successfully. 'true 'indicates that the request was successfully sent Example: true
    Constraints and limitations: not have
    Value range: true, false
    Default value: not have
  job_count
    integer    Parameter explanation: Total number of assignments Example: 7
    Constraints and limitations: not have
    Value range: Integer greater than or equal to 0
    Default value: not have
  jobs.[N].bad_row_count
    integer    The number of error records scanned during the execution of the Insert job Example: 666
    Constraints and limitations: not have
    Value range: Integer greater than or equal to 0
    Default value: not have
  jobs.[N].cpu_cost
    string    Accumulated CPU usage for homework Example: 15376
    Constraints and limitations: not have
    Value range: not have
    Default value: not have
  jobs.[N].database_name
    string    Record the database name where the table it operates on is located. Only jobs of type Import and Export have the 'datastabase-name' attribute Example: DB2
    Constraints and limitations: not have
    Value range: not have
    Default value: not have
  jobs.[N].detail
    string    JSON string of relevant column information for SQL query Example: { \ "type \": \ "struct \", \ "fields \": "[ { \ "name \": \ "name \", \ "type \": \ "string \", \ "nullitable \": true, \ "metadata \": { } }, { \ "name \": \ "age \", \ "type \": \ "integer \", \ "nullitable \": true, \ "metadata \": { } ]"
                                                                                                                                                                                                                                                          
    Constraints and limitations: String in JSON format
    Value range: not have
    Default value: not have
  jobs.[N].duration
    integer    Duration of homework execution, in milliseconds Example: 30000
    Constraints and limitations: not have
    Value range: Integer greater than or equal to 0
    Default value: not have
  jobs.[N].end_time
    integer    The end time of the assignment. It is a timestamp in milliseconds Example: 1502349803729
    Constraints and limitations: not have
    Value range: Integer greater than or equal to 0
    Default value: not have
  jobs.[N].engine_type
    string    Parameter explanation: engine type Example: spark
    Constraints and limitations: not have
    Value range: spark, hetuEngine
    Default value: not have
  jobs.[N].execution_details_path
    string    The storage path for the homework execution plan.
  jobs.[N].input_row_count
    integer    The number of records scanned during the execution of the Insert job Example: 66
    Constraints and limitations: not have
    Value range: Integer greater than or equal to 0
    Default value: not have
  jobs.[N].input_size
    integer    Size of scanned files during job execution Example: 5
    Constraints and limitations: not have
    Value range: Integer greater than or equal to 0
    Default value: not have
  jobs.[N].job_id
    string    Parameter explanation: Job ID Example: 6d2146a-c2d5-41bd-8ca0-ca9694ada992
    Constraints and limitations: not have
    Value range: not have
    Default value: not have
  jobs.[N].job_type
    string    Parameter explanation: Specify the type of homework to be queried, including DDL、DCL、IMPORT、EXPORT、QUERY、INSERT、DATA_MIGRATION、UPDATE、DELETE、RESTART_QUEUE、SCALE_QUEUE， To query all types of jobs, pass in ALL. Example: QUERY
    Constraints and limitations: not have
    Value range: DDL、DCL、IMPORT、EXPORT、QUERY、INSERT、DATA_MIGRATION、UPDATE、DELETE、RESTART_QUEUE、SCALE_QUEUE、ALL
    Default value: not have
  jobs.[N].message
    string    SQL statements for homework execution Example: success
    Constraints and limitations: not have
    Value range: not have
    Default value: not have
  jobs.[N].output_byte
    string    Output byte count of homework Example: 35
    Constraints and limitations: not have
    Value range: not have
    Default value: not have
  jobs.[N].owner
    string    Users who submit assignments Example: tenant1
    Constraints and limitations: not have
    Value range: not have
    Default value: not have
  jobs.[N].queue_name
    string    Column for homework submission Example: ci_sql
    Constraints and limitations: not have
    Value range: not have
    Default value: not have
  jobs.[N].result_count
    integer    The total number of results returned by the current job or the total number of results inserted by the insert job Example: 55
    Constraints and limitations: not have
    Value range: Integer greater than or equal to 0
    Default value: not have
  jobs.[N].result_format
    string    The storage format for homework results currently only supports CSV.
  jobs.[N].result_path
    string    The OBS path of the homework result.
  jobs.[N].start_time
    integer    The start time of the homework. It is a timestamp in milliseconds Example: 1502349803729
    Constraints and limitations: not have
    Value range: Integer greater than or equal to 0
    Default value: not have
  jobs.[N].statement
    string    SQL statements for homework execution Example: select * from t_json_002
    Constraints and limitations: not have
    Value range: not have
    Default value: not have
  jobs.[N].status
    string    The current status of this assignment Example: CANCELLED
    Constraints and limitations: not have
    Value range: LAUNCHING  RUNNING FINISHED  FAILED CANCELLED 
    Default value: not have
  jobs.[N].table_name
    string    Record the table name of its operation. Only jobs of type Import and Export have the 'tablename' attribute Example: t2
    Constraints and limitations: not have
    Value range: not have
    Default value: not have
  jobs.[N].tags.[N].key
    string    Key
  jobs.[N].tags.[N].value
    string    Value
  jobs.[N].with_column_header
    boolean    Import type job, record whether the imported data includes column names Example: true
    Constraints and limitations: not have
    Value range: true, false
    Default value: not have
  message
    string    Parameter explanation: System prompt message, when executed successfully, the message may be empty Example: Import data to table t2 started
    Constraints and limitations: not have
    Value range: not have
    Default value: not have
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "is_success": true,
  "job_count": 7,
  "jobs": [
    {
      "bad_row_count": 666,
      "cpu_cost": "15376",
      "database_name": "db2",
      "detail": "{\\\"type\\\":\\\"struct\\\",\\\"fields\\\":[{\\\"name\\\":\\\"name\\\",\\\"type\\\":\\\"string\\\",\\\"nullable\\\":true,\\\"metadata\\\":{}},{\\\"name\\\":\\\"age\\\",\\\"type\\\":\\\"integer\\\",\\\"nullable\\\":true,\\\"metadata\\\":{}}]}",
      "duration": 30000,
      "end_time": 1502349803729,
      "engine_type": "spark",
      "execution_details_path": "obs://bucketName/jobs/execution_details/xxx/2023/11/10/xxx",
      "input_row_count": 66,
      "input_size": 5,
      "job_id": "6d2146a0-c2d5-41bd-8ca0-ca9694ada992",
      "job_type": "QUERY",
      "message": "success",
      "output_byte": "35",
      "owner": "tenant1",
      "queue_name": "ci_sql",
      "result_count": 55,
      "result_format": "csv",
      "result_path": "obs://bucketName/jobs/result/xxx/2023/11/10/xxx",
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
      "with_column_header": true
    }
  ],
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
