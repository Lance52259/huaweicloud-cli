# ShowSingleJobExe

This API is used to query information about a specified job in an MRS cluster.

- Service: MRS (MRS)
- API Version: v2
- Request: `GET /v2/{{project_id}}/clusters/{{cluster_id}}/job-executions/{{job_execution_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    Cluster ID. For details on how to obtain the cluster ID, see [Obtaining the Cluster ID](https://support.huaweicloud.com/en-us/api-mrs/mrs_02_0091.html).
  --job_execution_id
    required    string    path    Job ID. For details on how to obtain the list of job IDs, see [Obtaining a Job ID](https://support.huaweicloud.com/en-us/api-mrs/mrs_02_0091.html).
```

## Examples

```bash
hcloud MRS ShowSingleJobExe/v2 --cli-profile=profileName --project_id=value --cluster_id=value --job_execution_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 202) fields:

```text
  job_detail.app_id
    string    Actual job ID.
  job_detail.arguments
    string    Running parameters.
  job_detail.elapsed_time
    integer    Running duration of a job. The unit is millisecond.
  job_detail.finished_time
    integer    Time when a job is completed. The unit is millisecond.
  job_detail.job_id
    string    Job ID.
  job_detail.job_name
    string    Job name. It contains 1 to 64 characters. Only letters, digits, hyphens (-), and underscores (_) are allowed.
  job_detail.job_progress
    number    Job execution progress.
  job_detail.job_result
    string    Final result of a job.
    - FAILED: The job fails to be executed.
    - KILLED: The job is manually terminated during execution.
    - UNDEFINED: The job is being executed.
    - SUCCEEDED: The job has been successfully executed.
  job_detail.job_state
    string    Execution status of a job.
    
    - FAILED: The job fails to be executed.
    - KILLED: The job is terminated.
    - NEW: The job is created.
    - NEW_SAVING: The job has been created and is being saved.
    - SUBMITTED: The job is submitted.
    - ACCEPTED: The job is accepted.
    - RUNNING: The job is running.
    - FINISHED: The job is completed.
  job_detail.job_type
    string    Type of a job.
    
    - MapReduce
    - SparkSubmit: Select SparkSubmit when querying SparkPython jobs.
    - HiveScript
    - HiveSql
    - DistCp, importing and exporting data
    - SparkScript
    - SparkSql
    - Flink
  job_detail.launcher_id
    string    Actual job ID.
  job_detail.properties
    string    Configuration parameter, which is used to configure **-d** parameters. The parameter contains a maximum of 2,048 characters. It cannot contain special characters ><|'`&!\\ but can be left blank.
  job_detail.queue
    string    Type of the resource queue used by a job.
  job_detail.started_time
    integer    Start time to run a job. The unit is millisecond.
  job_detail.submitted_time
    integer    Time when a job is submitted. The unit is millisecond.
  job_detail.tracking_url
    string    URL for accessing logs. Currently, only SparkSubmit jobs support this parameter.
    
    This parameter accesses the Yarn Web UI via the EIP bound to the cluster. If the EIP is unbound from the cluster on the VPC console, the MRS service data is not updated in a timely manner and the access fails. In this case, you can bind the EIP to the cluster again to rectify the fault.
  job_detail.user
    string    Name of the user who submits a job.
```

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "job_detail": {
    "app_id": "application_1564622673393_0007",
    "arguments": "[--class, org.apache.spark.examples.SparkPi, --driver-memory, 512MB, --num-executors, 1, --executor-cores, 1, --master, yarn-cluster, s3a://obs-test/jobs/spark/spark-examples_2.11-2.1.0.jar, 10000]",
    "elapsed_time": 86113,
    "finished_time": 1564626664930,
    "job_id": "431b135e-c090-489f-b1db-0abe3822b855",
    "job_name": "pyspark1",
    "job_progress": 100,
    "job_result": "SUCCEEDED",
    "job_state": "FINISHED",
    "job_type": "SparkSubmit",
    "launcher_id": "application_1564622673393_0006",
    "properties": "{}",
    "queue": "default",
    "started_time": 1564626578817,
    "submitted_time": 1564626561541,
    "user": "xxxx"
  }
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "0162",
  "error_msg": "Failed to query the job"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
