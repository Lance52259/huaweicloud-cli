# ShowJobExes

This API is used to query details about the execution object of a job. This API is incompatible with Sahara.

- Service: MRS (MRS)
- API Version: v1
- Request: `GET /v1.1/{{project_id}}/job-exes/{{job_exe_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --job_exe_id
    required    string    path    Job ID.
```

## Examples

```bash
hcloud MRS ShowJobExes/v1 --cli-profile=profileName --project_id=value --job_exe_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  job_execution.id
    string    Job ID.
  job_execution.create_at
    integer    Creation time, which is a 13-bit timestamp.
  job_execution.update_at
    integer    Update time, which is a 13-bit timestamp.
  job_execution.tenant_id
    string    Project ID. For details on how to obtain the project ID, see [Obtaining a Project ID](https://support.huaweicloud.com/en-us/api-mrs/mrs_02_0011.html).
  job_execution.job_id
    string    Job ID.
  job_execution.job_name
    string    Job name.
  job_execution.start_time
    integer    Start time of job execution, which is a 13-bit timestamp.
  job_execution.end_time
    integer    End time of job execution, which is a 13-bit timestamp.
  job_execution.cluster_id
    string    Cluster ID of a job.
  job_execution.group_id
    string    Group ID of a job.
  job_execution.jar_path
    string    Path of the JAR or SQL file for program execution.
  job_execution.input
    string    Path for inputting data.
  job_execution.output
    string    Path for outputting data.
  job_execution.job_log
    string    Address for storing job logs.
  job_execution.job_type
    integer    Job type code.
    
     - 1: MapReduce
     - 2: Spark
     - 3: Hive Script
     - 4: HiveSQL (not supported currently)
     - 5: DistCp
     - 6: Spark Script
     - 7: Spark SQL (not supported in this API currently)
  job_execution.file_action
    string    Data import and export.
  job_execution.arguments
    string    Key parameter for program execution. The parameter is specified by the function of the user's program. MRS is only responsible for loading the parameter. This parameter can be empty.
  job_execution.hql
    string    HiveQL statement.
  job_execution.job_state
    integer    Job status code.
    
     - 1: Terminated
     - 2: Running
     - 3: Completed
     - 4: Abnormal
  job_execution.job_final_status
    integer    Final job status.
    
     - 0: unfinished
     - 1: terminated due to an execution error
     - 2: executed successfully
     - 3: canceled
  job_execution.hive_script_path
    string    Address of the Hive script.
  job_execution.create_by
    string    User ID for creating jobs.
  job_execution.finished_step
    integer    Number of completed steps.
  job_execution.job_main_id
    string    Main ID of a job.
  job_execution.job_step_id
    string    Step ID of a job.
  job_execution.postpone_at
    integer    Delay time, which is a 13-bit timestamp.
  job_execution.step_name
    string    Step name of a job.
  job_execution.step_num
    integer    Number of steps.
  job_execution.task_num
    integer    Number of tasks.
  job_execution.update_by
    string    User ID for updating jobs.
  job_execution.spend_time
    number    Duration of job execution (unit, second).
  job_execution.step_seq
    integer    Step sequence of a job.
  job_execution.progress
    string    Job execution progress.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job_execution": {
    "arguments": "wordcount",
    "cluster_id": "8b1d55f6-150e-45e2-8347-b2ca608d366b",
    "create_at": "1484240559176",
    "create_by": "3f99e3319a8943ceb15c584f3325d064",
    "end_time": null,
    "file_action": "",
    "finished_step": "0",
    "group_id": "632863d5-15d4-4691-9dc1-1a72340cb097",
    "hive_script_path": "s3a://jp-test1/program/Hivescript.sql",
    "hql": null,
    "id": "632863d5-15d4-4691-9dc1-1a72340cb097",
    "input": "s3a://jp-test1/input/",
    "jar_path": "s3a://jp-test1/program/Hivescript.sql",
    "job_final_status": "1",
    "job_id": "632863d5-15d4-4691-9dc1-1a72340cb097",
    "job_log": "s3a://jp-test1/joblogs/",
    "job_main_id": "",
    "job_name": "hive_script",
    "job_state": "3",
    "job_step_id": "",
    "job_type": "3",
    "output": "s3a://jp-test1/output/",
    "postpone_at": "1484240558705",
    "progress": "first progress",
    "spend_time": null,
    "start_time": "1484240559176",
    "step_name": "",
    "step_num": "0",
    "step_seq": "222",
    "task_num": "0",
    "tenant_id": "3f99e3319a8943ceb15c584f3325d064",
    "update_at": "1484240559176",
    "update_by": "3f99e3319a8943ceb15c584f3325d064"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
