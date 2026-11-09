# CreateAndStartRandomClusterJob

This API is used to create and execute a job in a random cluster.

- Service: CDM (CDM)
- API Version: v1
- Request: `POST /v1.1/{{project_id}}/clusters/job`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    required    string    header    Request language
  --clusters.[N]
    required    array<string>    body    IDs of CDM clusters. The system selects a random cluster in running state from the specified clusters and creates and executes a migration job in the cluster.
  --jobs.[N].driver-config-values.configs.[N].inputs.[N].name
    required    string    body    Parameter name
  --jobs.[N].driver-config-values.configs.[N].inputs.[N].value
    required    object    body    Parameter value
  --jobs.[N].driver-config-values.configs.[N].name
    required    string    body    Configuration name. The value is **fromJobConfig** for a source job, **toJobConfig** for a destination job, and **linkConfig** for a link.
  --jobs.[N].from-config-values.configs.[N].inputs.[N].name
    required    string    body    Parameter name
  --jobs.[N].from-config-values.configs.[N].inputs.[N].value
    required    object    body    Parameter value
  --jobs.[N].from-config-values.configs.[N].name
    required    string    body    Configuration name. The value is **fromJobConfig** for a source job, **toJobConfig** for a destination job, and **linkConfig** for a link.
  --jobs.[N].from-connector-name
    required    string    body    Source link type
  --jobs.[N].from-link-name
    required    string    body    Source link name
  --jobs.[N].job_type
    required    string    body    Job type
    - **NORMAL_JOB**: table/file migration 
    - **BATCH_JOB**: entire DB migration 
    - **SCENARIO_JOB**: scenario migration
  --jobs.[N].name
    required    string    body    Job name, which contains 1 to 240 characters
  --jobs.[N].to-config-values.configs.[N].inputs.[N].name
    required    string    body    Parameter name
  --jobs.[N].to-config-values.configs.[N].inputs.[N].value
    required    object    body    Parameter value
  --jobs.[N].to-config-values.configs.[N].name
    required    string    body    Configuration name. The value is **fromJobConfig** for a source job, **toJobConfig** for a destination job, and **linkConfig** for a link.
  --jobs.[N].to-connector-name
    required    string    body    Destination link type
  --jobs.[N].to-link-name
    required    string    body    Destination link name
  --jobs.[N].bytes_read
    optional    integer    body    Number of read bytes
  --jobs.[N].bytes_written
    optional    integer    body    Number of written bytes
  --jobs.[N].creation-date
    optional    integer    body    Time when the job was created, accurate to millisecond
  --jobs.[N].creation-user
    optional    string    body    User who created the job
  --jobs.[N].delete_rows
    optional    integer    body    Number of deleted rows
  --jobs.[N].driver-config-values.configs.[N].id
    optional    integer    body    Configuration ID
  --jobs.[N].driver-config-values.configs.[N].inputs.[N].type
    optional    string    body    Value type
  --jobs.[N].driver-config-values.configs.[N].type
    optional    string    body    Configuration type
  --jobs.[N].driver-config-values.extended-configs.name
    optional    string    body    Name
  --jobs.[N].driver-config-values.extended-configs.value
    optional    string    body    Value
  --jobs.[N].enabled
    optional    boolean    body    Whether to activate the link
  --jobs.[N].execute_create_date
    optional    integer    body    Execution creation date
  --jobs.[N].execute_start_date
    optional    integer    body    Execution start date
  --jobs.[N].execute_update_date
    optional    integer    body    Execution update date
  --jobs.[N].external_id
    optional    string    body    External ID
  --jobs.[N].files_read
    optional    integer    body    Number of read files
  --jobs.[N].files_written
    optional    integer    body    Number of written files
  --jobs.[N].flag
    optional    integer    body    Flag
  --jobs.[N].from-config-values.configs.[N].id
    optional    integer    body    Configuration ID
  --jobs.[N].from-config-values.configs.[N].inputs.[N].type
    optional    string    body    Value type
  --jobs.[N].from-config-values.configs.[N].type
    optional    string    body    Configuration type
  --jobs.[N].from-config-values.extended-configs.name
    optional    string    body    Name
  --jobs.[N].from-config-values.extended-configs.value
    optional    string    body    Value
  --jobs.[N].group_name
    optional    string    body    Group name
  --jobs.[N].id
    optional    integer    body    Job ID
  --jobs.[N].is_incre_job
    optional    boolean    body    Incremental or not
  --jobs.[N].is_incrementing
    optional    boolean    body    Incremental or not
  --jobs.[N].is_use_sql
    optional    boolean    body    Whether to use SQL statements
  --jobs.[N].rows_read
    optional    integer    body    Number of rows that are read
  --jobs.[N].rows_written
    optional    integer    body    Number of written rows
  --jobs.[N].status
    optional    string    body    Job execution status
    - **BOOTING**: The job is starting. 
    - **RUNNING**: The job is running. 
    - **SUCCEEDED**: The job was successfully executed. 
    - **FAILED**: The job execution failed.
    - **NEW**: The job was not executed.
  --jobs.[N].to-config-values.configs.[N].id
    optional    integer    body    Configuration ID
  --jobs.[N].to-config-values.configs.[N].inputs.[N].type
    optional    string    body    Value type
  --jobs.[N].to-config-values.configs.[N].type
    optional    string    body    Configuration type
  --jobs.[N].to-config-values.extended-configs.name
    optional    string    body    Name
  --jobs.[N].to-config-values.extended-configs.value
    optional    string    body    Value
  --jobs.[N].type
    optional    string    body    Task type
  --jobs.[N].update-date
    optional    integer    body    Time when the job was last updated, accurate to millisecond
  --jobs.[N].update-user
    optional    string    body    User who last updated the job
  --jobs.[N].update_rows
    optional    integer    body    Number of updated rows
  --jobs.[N].write_rows
    optional    integer    body    Number of written rows
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CDM CreateAndStartRandomClusterJob --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CDM CreateAndStartRandomClusterJob --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "clusters": [
      {}
    ],
    "jobs": [
      {
        "bytes_read": 1521288,
        "bytes_written": 1521288,
        "creation-date": 1628327321403,
        "creation-user": "cdm",
        "delete_rows": 1,
        "driver-config-values": {
          "configs": [
            {
              "id": 79,
              "inputs": [
                {
                  "name": "fromJobConfig.schemaName",
                  "type": "STRING",
                  "value": "rf_database"
                }
              ],
              "name": "fromJobConfig",
              "type": "link"
            }
          ],
          "extended-configs": {
            "name": "string",
            "value": "string"
          }
        },
        "enabled": true,
        "execute_create_date": 1496654788622,
        "execute_start_date": 1496654788622,
        "execute_update_date": 1496654788622,
        "external_id": "job_local1202051771_0002",
        "files_read": 1,
        "files_written": 1,
        "flag": 0,
        "from-config-values": {
          "configs": [
            {
              "id": 79,
              "inputs": [
                {
                  "name": "fromJobConfig.schemaName",
                  "type": "STRING",
                  "value": "rf_database"
                }
              ],
              "name": "fromJobConfig",
              "type": "link"
            }
          ],
          "extended-configs": {
            "name": "string",
            "value": "string"
          }
        },
        "from-connector-name": "generic-jdbc-connector",
        "from-link-name": "mysql_link",
        "group_name": "DEFAULT",
        "id": 1,
        "is_incre_job": false,
        "is_incrementing": false,
        "is_use_sql": false,
        "job_type": "NORMAL_JOB",
        "name": "mysql2hive",
        "rows_read": 60,
        "rows_written": 1,
        "status": "BOOTING",
        "to-config-values": {
          "configs": [
            {
              "id": 79,
              "inputs": [
                {
                  "name": "fromJobConfig.schemaName",
                  "type": "STRING",
                  "value": "rf_database"
                }
              ],
              "name": "fromJobConfig",
              "type": "link"
            }
          ],
          "extended-configs": {
            "name": "string",
            "value": "string"
          }
        },
        "to-connector-name": "generic-jdbc-connector",
        "to-link-name": "hive_link",
        "type": "NORMAL_JOB",
        "update-date": 1628327531681,
        "update-user": "cdm",
        "update_rows": 1,
        "write_rows": 1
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
hcloud CDM CreateAndStartRandomClusterJob --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  submissions.[N].isIncrementing
    boolean    Whether the job migrates incremental data
  submissions.[N].delete_rows
    integer    Number of deleted rows
  submissions.[N].update_rows
    integer    Number of updated rows
  submissions.[N].write_rows
    integer    Number of written rows
  submissions.[N].submission-id
    integer    ID of the submitted job
  submissions.[N].job-name
    string    Job name
  submissions.[N].creation-user
    string    User who created the job
  submissions.[N].creation-date
    integer    Job creation time, accurate to millisecond
  submissions.[N].execute-date
    integer    Job execution time
  submissions.[N].progress
    number    Job progress. If a job fails, the value is **-1**. Otherwise, the value ranges from 0 to 100.
  submissions.[N].status
    string    Job status
    - **BOOTING**: The job is starting.
    - **FAILURE_ON_SUBMIT**: The job failed to be submitted.
    - **RUNNING**: The job is running. 
    - **SUCCEEDED**: The job was successfully executed. 
    - **FAILED**: The job execution failed.
    - **UNKNOWN**: The job status is unknown.
    - **NEVER_EXECUTED**: The job was not executed.
  submissions.[N].isStopingIncrement
    string    Whether to stop incremental data migration
  submissions.[N].is-execute-auto
    boolean    Whether to execute the job as scheduled
  submissions.[N].last-update-date
    integer    Time when the job was last updated
  submissions.[N].last-update-user
    string    User who last updated the job status
  submissions.[N].isDeleteJob
    boolean    Whether to delete the job after it is executed
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "submissions": [
    {
      "creation-date": 1635909057030,
      "creation-user": "mwx5316849",
      "delete_rows": 0,
      "is-execute-auto": false,
      "isDeleteJob": false,
      "isIncrementing": false,
      "isStopingIncrement": "",
      "job-name": "obs2obs-03",
      "last-update-date": 1635909057030,
      "last-update-user": "mwx5316849",
      "progress": 0,
      "status": "PENDING",
      "submisson-id": 13,
      "update_rows": 0,
      "write_rows": 0
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
