# ShowSubmissions

This API is used to query the job execution history.

- Service: CDM (CDM)
- API Version: v1
- Request: `GET /v1.1/{{project_id}}/clusters/{{cluster_id}}/cdm/submissions`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    Cluster ID
  --jname
    required    string    query    Job name
```

## Examples

```bash
hcloud CDM ShowSubmissions --cli-profile=profileName --project_id=value --cluster_id=value --jname=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  submissions.[N].isIncrementing
    boolean    Whether the job migrates incremental data
  submissions.[N].job-name
    string    Job name
  submissions.[N].counters.org.apache.sqoop.submission.counter.SqoopCounters.BYTES_WRITTEN
    integer    Number of bytes that are written
  submissions.[N].counters.org.apache.sqoop.submission.counter.SqoopCounters.TOTAL_FILES
    integer    Total number of files
  submissions.[N].counters.org.apache.sqoop.submission.counter.SqoopCounters.ROWS_READ
    integer    Number of rows that are read
  submissions.[N].counters.org.apache.sqoop.submission.counter.SqoopCounters.BYTES_READ
    integer    Number of bytes that are read
  submissions.[N].counters.org.apache.sqoop.submission.counter.SqoopCounters.ROWS_WRITTEN
    integer    Number of rows that are written
  submissions.[N].counters.org.apache.sqoop.submission.counter.SqoopCounters.FILES_WRITTEN
    integer    Number of files that are written
  submissions.[N].counters.org.apache.sqoop.submission.counter.SqoopCounters.FILES_READ
    integer    Number of files that are read
  submissions.[N].counters.org.apache.sqoop.submission.counter.SqoopCounters.TOTAL_SIZE
    integer    Total number of bytes
  submissions.[N].counters.org.apache.sqoop.submission.counter.SqoopCounters.FILES_SKIPPED
    integer    Number of files that are skipped
  submissions.[N].counters.org.apache.sqoop.submission.counter.SqoopCounters.ROWS_WRITTEN_SKIPPED
    integer    Number of rows that are skipped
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
  submissions.[N].creation-user
    string    User who created the job
  submissions.[N].creation-date
    integer    Creation time
  submissions.[N].external-id
    string    Job ID
  submissions.[N].progress
    number    Job progress. If a job fails, the value is **-1**. Otherwise, the value ranges from 0 to 100.
  submissions.[N].submission-id
    integer    Job submission ID
  submissions.[N].delete_rows
    integer    Number of deleted rows
  submissions.[N].update_rows
    integer    Number of updated rows
  submissions.[N].write_rows
    integer    Number of written rows
  submissions.[N].execute-date
    integer    Execution time
  submissions.[N].status
    string    Job status
    - **BOOTING**: The job is starting.
    - **FAILURE_ON_SUBMIT**: The job failed to be submitted.
    - **RUNNING**: The job is running. 
    - **SUCCEEDED**: The job was successfully executed. 
    - **FAILED**: The job execution failed.
    - **UNKNOWN**: The job status is unknown.
    - **NEVER_EXECUTED**: The job was not executed.
  submissions.[N].error-details
    string    Error details. This parameter is available only when **status** is **FAILED**.
  submissions.[N].error-summary
    string    Error summary. This parameter is available only when **status** is **FAILED**.
  total
    integer    Total number of historical records for a job
  page_no
    integer    Page number
  page_size
    integer    Number of records on each page. The default value is **10**.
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
