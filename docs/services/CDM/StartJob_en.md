# StartJob

This API is used to start a job.

- Service: CDM (CDM)
- API Version: v1
- Request: `PUT /v1.1/{{project_id}}/clusters/{{cluster_id}}/cdm/job/{{job_name}}/start`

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
  --variables
    optional    object    body    Start a job and configure variable parameters. If no variable is configured for the job, the object is empty.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CDM StartJob --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CDM StartJob --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "variables": "value"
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
hcloud CDM StartJob --cli-profile=profileName --cli-jsonInput=request.json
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
      "creation-date": 1536905778725,
      "creation-user": "cdm",
      "job-name": "jdbc2hive",
      "progress": 1,
      "status": "BOOTING"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
