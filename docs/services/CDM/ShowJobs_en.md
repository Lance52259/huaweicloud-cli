# ShowJobs

This API is used to query jobs.

- Service: CDM (CDM)
- API Version: v1
- Request: `GET /v1.1/{{project_id}}/clusters/{{cluster_id}}/cdm/job/{{job_name}}`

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
    required    string    path    Job name. When this parameter is set to **all**, all jobs are to be queried.
  --filter
    optional    string    query    When **job_name** is **all**, this parameter is used for fuzzy job filtering.
  --jobType
    optional    string    query    Type of the jobs to be queried
    - **jobType=NORMAL_JOB**: table/file migration job 
    - **jobType=BATCH_JOB**: entire DB migration job
    - **jobType=SCENARIO_JOB**: scenario migration job 
    If this parameter is not specified, only table/file migration jobs are queried by default.
  --page_no
    optional    integer    query    Page number
  --page_size
    optional    integer    query    Number of jobs on each page. The value ranges from 10 to 100.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CDM ShowJobs --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CDM ShowJobs --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "cluster_id": "value",
    "job_name": "value",
    "project_id": "value"
  },
  "query": {
    "filter": "value",
    "jobType": "value",
    "page_no": 1,
    "page_size": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CDM ShowJobs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Number of jobs
  jobs.[N].job_type
    string    Job type
    - **NORMAL_JOB**: table/file migration 
    - **BATCH_JOB**: entire DB migration 
    - **SCENARIO_JOB**: scenario migration
  jobs.[N].from-connector-name
    string    Source link type
  jobs.[N].to-config-values.configs.[N].inputs.[N].name
    string    Parameter name
  jobs.[N].to-config-values.configs.[N].inputs.[N].value
    object    Parameter value
  jobs.[N].to-config-values.configs.[N].inputs.[N].type
    string    Value type
  jobs.[N].to-config-values.configs.[N].name
    string    Configuration name. The value is **fromJobConfig** for a source job, **toJobConfig** for a destination job, and **linkConfig** for a link.
  jobs.[N].to-config-values.configs.[N].id
    integer    Configuration ID
  jobs.[N].to-config-values.configs.[N].type
    string    Configuration type
  jobs.[N].to-config-values.extended-configs.name
    string    Name
  jobs.[N].to-config-values.extended-configs.value
    string    Value
  jobs.[N].to-link-name
    string    Destination link name
  jobs.[N].driver-config-values.configs.[N].inputs.[N].name
    string    Parameter name
  jobs.[N].driver-config-values.configs.[N].inputs.[N].value
    object    Parameter value
  jobs.[N].driver-config-values.configs.[N].inputs.[N].type
    string    Value type
  jobs.[N].driver-config-values.configs.[N].name
    string    Configuration name. The value is **fromJobConfig** for a source job, **toJobConfig** for a destination job, and **linkConfig** for a link.
  jobs.[N].driver-config-values.configs.[N].id
    integer    Configuration ID
  jobs.[N].driver-config-values.configs.[N].type
    string    Configuration type
  jobs.[N].driver-config-values.extended-configs.name
    string    Name
  jobs.[N].driver-config-values.extended-configs.value
    string    Value
  jobs.[N].from-config-values.configs.[N].inputs.[N].name
    string    Parameter name
  jobs.[N].from-config-values.configs.[N].inputs.[N].value
    object    Parameter value
  jobs.[N].from-config-values.configs.[N].inputs.[N].type
    string    Value type
  jobs.[N].from-config-values.configs.[N].name
    string    Configuration name. The value is **fromJobConfig** for a source job, **toJobConfig** for a destination job, and **linkConfig** for a link.
  jobs.[N].from-config-values.configs.[N].id
    integer    Configuration ID
  jobs.[N].from-config-values.configs.[N].type
    string    Configuration type
  jobs.[N].from-config-values.extended-configs.name
    string    Name
  jobs.[N].from-config-values.extended-configs.value
    string    Value
  jobs.[N].to-connector-name
    string    Destination link type
  jobs.[N].name
    string    Job name, which contains 1 to 240 characters
  jobs.[N].from-link-name
    string    Source link name
  jobs.[N].creation-user
    string    User who created the job
  jobs.[N].creation-date
    integer    Time when the job was created, accurate to millisecond
  jobs.[N].update-date
    integer    Time when the job was last updated, accurate to millisecond
  jobs.[N].is_incre_job
    boolean    Incremental or not
  jobs.[N].flag
    integer    Flag
  jobs.[N].files_read
    integer    Number of read files
  jobs.[N].update-user
    string    User who last updated the job
  jobs.[N].external_id
    string    External ID
  jobs.[N].type
    string    Task type
  jobs.[N].execute_start_date
    integer    Execution start date
  jobs.[N].delete_rows
    integer    Number of deleted rows
  jobs.[N].enabled
    boolean    Whether to activate the link
  jobs.[N].bytes_written
    integer    Number of written bytes
  jobs.[N].id
    integer    Job ID
  jobs.[N].is_use_sql
    boolean    Whether to use SQL statements
  jobs.[N].update_rows
    integer    Number of updated rows
  jobs.[N].group_name
    string    Group name
  jobs.[N].bytes_read
    integer    Number of read bytes
  jobs.[N].execute_update_date
    integer    Execution update date
  jobs.[N].write_rows
    integer    Number of written rows
  jobs.[N].rows_written
    integer    Number of written rows
  jobs.[N].rows_read
    integer    Number of rows that are read
  jobs.[N].files_written
    integer    Number of written files
  jobs.[N].is_incrementing
    boolean    Incremental or not
  jobs.[N].execute_create_date
    integer    Execution creation date
  jobs.[N].status
    string    Job execution status
    - **BOOTING**: The job is starting. 
    - **RUNNING**: The job is running. 
    - **SUCCEEDED**: The job was successfully executed. 
    - **FAILED**: The job execution failed.
    - **NEW**: The job was not executed.
  page_no
    integer    Page number. Jobs on the specified page will be returned.
  page_size
    integer    Number of jobs on each page.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "jobs": [
    {
      "driver-config-values": {
        "configs": [
          {
            "inputs": [
              {
                "name": "throttlingConfig.numExtractors",
                "value": "1"
              },
              {
                "name": "throttlingConfig.submitToCluster",
                "value": "false"
              },
              {
                "name": "throttlingConfig.numLoaders",
                "value": "1"
              },
              {
                "name": "throttlingConfig.recordDirtyData",
                "value": "false"
              }
            ],
            "name": "throttlingConfig"
          },
          {
            "inputs": [],
            "name": "jarConfig"
          },
          {
            "inputs": [
              {
                "name": "schedulerConfig.isSchedulerJob",
                "value": "false"
              },
              {
                "name": "schedulerConfig.disposableType",
                "value": "NONE"
              }
            ],
            "name": "schedulerConfig"
          },
          {
            "inputs": [],
            "name": "transformConfig"
          },
          {
            "inputs": [
              {
                "name": "retryJobConfig.retryJobType",
                "value": "NONE"
              }
            ],
            "name": "retryJobConfig"
          }
        ]
      },
      "from-config-values": {
        "configs": [
          {
            "inputs": [
              {
                "name": "fromJobConfig.index",
                "value": "52est"
              },
              {
                "name": "fromJobConfig.type",
                "value": "est_array"
              },
              {
                "name": "fromJobConfig.columnList",
                "value": "array_f1_int:long\u0026array_f2_text:string\u0026array_f3_object:nested"
              },
              {
                "name": "fromJobConfig.splitNestedField",
                "value": "false"
              }
            ],
            "name": "fromJobConfig"
          }
        ]
      },
      "from-connector-name": "elasticsearch-connector",
      "from-link-name": "css",
      "job_type": "NORMAL_JOB",
      "name": "es_css",
      "to-config-values": {
        "configs": [
          {
            "inputs": [
              {
                "name": "toJobConfig.streamName",
                "value": "dis-lkGm"
              },
              {
                "name": "toJobConfig.separator",
                "value": "|"
              },
              {
                "name": "toJobConfig.columnList",
                "value": "1\u00262\u00263"
              }
            ],
            "name": "toJobConfig"
          }
        ]
      },
      "to-connector-name": "dis-connector",
      "to-link-name": "dis"
    }
  ],
  "page_no": 1,
  "page_size": 10,
  "total": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
