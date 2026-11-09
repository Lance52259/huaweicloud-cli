# ShowSqlJobProgress

This API is used to obtain the job execution progress. If a job is being executed, information about its subjobs can be obtained. If a job has just started or has ended, information about its subjobs cannot be obtained.

- Service: DLI (DLI)
- API Version: v1
- Request: `GET /v1/{{project_id}}/jobs/{{job_id}}/progress`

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
hcloud DLI ShowSqlJobProgress --cli-profile=profileName --project_id=value --job_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  is_success
    boolean    Whether the request is executed. Value **true** indicates that the request is successfully executed.
  job_id
    string    Job ID.
  message
    string    System prompt. If execution succeeds, the message may be left blank.
  progress
    number    Progress of a running subjob or the entire job. The value can only be a rough estimate of the subjob progress and does not indicate the detailed job progress. There are two meanings: 1. If the job is just started or being submitted, the progress is displayed as 0. If the job execution is complete, the progress is displayed as 1. In this case, progress indicates the running progress of the entire job. Because no subjob is running, sub_job_id is not displayed. 2. If a subjob is running, the running progress of the subjob is displayed. The calculation method of progress is as follows: Number of completed tasks of the subjob/Total number of tasks of the subjob. In this case, progress indicates the running progress of the subjob, and sub_job_id indicates the subjob ID.
  status
    string    Job status.
  sub_job_id
    integer    ID of a subjob that is running. If the subjob is not running or it is already finished, the subjob ID may be empty.
  sub_jobs.[N].completion_time
    string    Completion time of a subjob, corresponding to the completionTime of the open-source Spark JobData.
  sub_jobs.[N].description
    string    Description of a subjob, corresponding to the description of the open-source spark JobData.
  sub_jobs.[N].id
    integer    Subjob ID, corresponding to jobId of the open-source spark JobData.
  sub_jobs.[N].job_group
    string    ID of a DLI job, corresponding to the jobGroup of open-source Spark JobData.
  sub_jobs.[N].killed_tasks_summary.{*}
    integer    Summary of the killed tasks in the subjob, corresponding to killedTasksSummary of open-source spark JobData.
  sub_jobs.[N].name
    string    Subjob name, corresponding to the name of the open-source spark JobData.
  sub_jobs.[N].num_active_stages
    integer    Number of stages that are running in the subjob, corresponding to numActiveStages of the open-source Spark JobData.
  sub_jobs.[N].num_active_tasks
    integer    Number of running tasks in a subjob, corresponding to numActiveTasks of the open-source Spark JobData.
  sub_jobs.[N].num_completed_indices
    integer    Subjob completion index, corresponding to the numCompletedIndices of the open-source Spark JobData.
  sub_jobs.[N].num_completed_stages
    integer    Number of stages that have been completed in the subjob, corresponding to numCompletedStages of the open-source Spark JobData.
  sub_jobs.[N].num_completed_tasks
    integer    Number of tasks that have been completed in a subjob, corresponding to numCompletedTasks of open-source Spark JobData.
  sub_jobs.[N].num_failed_stages
    integer    Number of failed stages in a subjob, corresponding to numFailedStages of the open-source Spark JobData.
  sub_jobs.[N].num_failed_tasks
    integer    Number of subtasks that fail to be skipped, corresponding to numFailedTasks of open-source Spark JobData.
  sub_jobs.[N].num_killed_tasks
    integer    Number of tasks killed in the subjob, corresponding to numKilledTasks of the open-source Spark JobData.
  sub_jobs.[N].num_skipped_stages
    integer    Number of stages skipped in the subjob, corresponding to numSkippedStages of the open-source Spark JobData.
  sub_jobs.[N].num_skipped_tasks
    integer    Number of tasks skipped in a subjob, corresponding to numSkippedTasks of open-source Spark JobData.
  sub_jobs.[N].num_tasks
    integer    Number of subjobs, corresponding to numTasks of the open-source Spark JobData.
  sub_jobs.[N].stage_ids.[N]
    array<integer>    Stage ID of the subjob, corresponding to the stageIds of the open-source spark JobData.
  sub_jobs.[N].status
    string    Subjob status, corresponding to the status of open-source spark JobData.
  sub_jobs.[N].submission_time
    string    Submission time of a subjob, corresponding to the submissionTime of open-source Spark JobData.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "is_success": true,
  "job_id": "85798b38-ae44-48eb-bb90-7cf0dcdafe7b",
  "message": "",
  "progress": 0,
  "status": "RUNNING",
  "sub_job_id": 0,
  "sub_jobs": [
    {
      "id": 0,
      "job_group": "85798b38-ae44-48eb-bb90-7cf0dcdafe7b",
      "name": "runJob at FileFormatWriter.scala:266",
      "num_active_stages": 1,
      "num_active_tasks": 1,
      "num_completed_indices": 0,
      "num_completed_stages": 0,
      "num_completed_tasks": 0,
      "num_failed_stages": 0,
      "num_failed_tasks": 0,
      "num_killed_tasks": 0,
      "num_skipped_stages": 0,
      "num_skipped_tasks": 0,
      "num_tasks": 1,
      "stage_ids": [
        0
      ],
      "status": "RUNNING",
      "submission_time": "Mon Jul 27 17:24:03 CST 2020"
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DLI.0999",
  "error_msg": "The queue backend version is too old or the queue is busy."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
