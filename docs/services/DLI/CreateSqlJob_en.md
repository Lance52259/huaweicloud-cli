# CreateSqlJob

This API is used to submit jobs to a queue using SQL statements. The job types support DDL, DCL, IMPORT, QUERY, and INSERT. Functions of IMPORT are the same as that of importing data. The difference lies in the implementation method.

- Service: DLI (DLI)
- API Version: v1
- Request: `POST /v1.0/{{project_id}}/jobs/submit-job`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --sql
    required    string    body    Parameter explanation: SQL statement to be executed Example: desc table1
    Constraints and limitations: not have
    Value range: not have
    Default value: not have
  --conf.[N]
    optional    array<string>    body    Parameter explanation: The user sets the configuration parameters for this job in the form of "key=value" Example: spark. sql. files. maxRecordsPerFile=0, spark. sql. shuffle. sections=200
    Constraints and limitations: A string array whose elements satisfy the key=value format
    Value range: not have
    Default value: dli.sql.sqlasync.enabled = true
  --current_catalog
    optional    string    body    Parameter explanation: Default catalog for pending assignments Example: DLI
    Constraints and limitations: Match the regular expression '^(?!_)(?![0-9]+$)[A-Za-z0-9_]*$' with a string length in the range of [0,128]
    Value range: not have
    Default value: not have
  --currentdb
    optional    string    body    Parameter explanation: The database where the SQL statement is executed. When creating a new database, this parameter is not required Example: db1
    Constraints and limitations: Match the regular expression '^(?!_)(?![0-9]+$)[A-Za-z0-9_]*$' with a string length in the range of [0,128]
    Value range: not have
    Default value: not have
  --engine_type
    optional    string    body    Parameter explanation: The queue engine name for the pending assignment must contain only English letters Example: HetuEngine
    Constraints and limitations: not have
    Value range: hetuEngine,spark
    Default value: not have
  --queue_name
    optional    string    body    Parameter explanation: The queue name for the pending assignment can only contain numbers, English letters, and underscores, but cannot be a pure number and cannot start with an underline Example: q1
    Constraints and limitations: Match the regular expression '^(?!_)(?![0-9]+$)[A-Za-z0-9_]*$' with a string length in the range of [1,128]
    Value range: not have
    Default value: not have
  --tags.[N].key
    optional    string    body    Key
  --tags.[N].value
    optional    string    body    Value
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DLI CreateSqlJob --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DLI CreateSqlJob --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "conf": [
      {}
    ],
    "current_catalog": "value",
    "currentdb": "value",
    "engine_type": "value",
    "queue_name": "value",
    "sql": "value",
    "tags": [
      {
        "key": "value",
        "value": "value"
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DLI CreateSqlJob --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  is_success
    boolean    Parameter explanation: When 'job_type' is 'DCL', it indicates whether the request execution was successful. 'true 'indicates successful execution of the request Example: true
    Constraints and limitations: not have
    Value range: true,false
    Default value: not have
  job_id
    string    Parameter explanation: This SQL statement will generate and submit a new job, return the ID of this job, which can be used to obtain the job status and job results Example: 8ecb0777-9c70-4529-9935-29ea0946039c
    Constraints and limitations: not have
    Value range: not have
    Default value: not have
  job_mode
    string    Parameter explanation: Indicate the execution mode of the homework, whether it is synchronous or asynchronous Example: async
    Constraints and limitations: not have
    Value range: async sync
    Default value: not have enum:
      - async
      - sync
  job_type
    string    Parameter explanation: Specify the type of homework to be queried, including DDL、DCL、IMPORT、EXPORT、QUERY、INSERT、DATA_MIGRATION、UPDATE、DELETE、RESTART_QUEUE、SCALE_QUEUE， To query all types of jobs, pass in ALL. Example: QUERY
    Constraints and limitations: not have
    Value range: DDL、DCL、IMPORT、EXPORT、QUERY、INSERT、DATA_MIGRATION、UPDATE、DELETE、RESTART_QUEUE、SCALE_QUEUE、ALL
    Default value: not have enum:
      - DDL
      - DCL
      - IMPORT
      - EXPORT
      - QUERY
      - INSERT
      - DATA_MIGRATION
      - UPDATE
      - DELETE
      - RESTART_QUEUE
      - SCALE_QUEUE
      - ALL
  message
    string    Parameter explanation: System prompt message, when executed successfully, the message may be empty Example: success
    Constraints and limitations: not have
    Value range: not have
    Default value: not have
  rows
    array    Parameter explanation: When the statement type is DDL, directly return its execution result Example: [ [ "c1", "int", null ], [ "c2", "string", null ] ]
    Constraints and limitations: not have
    Value range: not have
    Default value: not have
  schema
    array    Parameter explanation: When the statement type is DDL, return the column name and type of its result Example: [ { "col_name": "string" }, { "dataotype": "string" }, { "comment": "string" } ]
    Constraints and limitations: not have
    Value range: not have
    Default value: not have
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "is_success": true,
  "job_id": "8ecb0777-9c70-4529-9935-29ea0946039c",
  "job_mode": "async",
  "job_type": "DCL",
  "message": "success",
  "rows": [
    [
      {}
    ]
  ],
  "schema": "[{\"col_name\": \"string\"},{\"data_type\": \"string\"},{\"comment\": \"string\"}]"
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
