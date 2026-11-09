# UpdateJob

This API is used to modify a job.

- Service: CDM (CDM)
- API Version: v1
- Request: `PUT /v1.1/{{project_id}}/clusters/{{cluster_id}}/cdm/job/{{job_name}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    Cluster ID
  --job_name
    required    string    path    Job name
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

Run `hcloud CDM UpdateJob --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CDM UpdateJob --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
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
    "cluster_id": "value",
    "job_name": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CDM UpdateJob --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  validation-result.[N].message
    string    Error message
  validation-result.[N].status
    string    ERROR,WARNING
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "validation-result": [
    {},
    {},
    {}
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "code": "Cdm.0095",
  "errCode": "Cdm.00095",
  "externalMessage": "A job with the name obs-obs does not exist.",
  "message": "A job with the name obs-obs does not exist."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
