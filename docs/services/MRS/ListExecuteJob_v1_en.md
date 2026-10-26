# ListExecuteJob

This API is used to query the execution object list of all jobs. This API is incompatible with Sahara.

- Service: MRS (MRS)
- API Version: v1
- Request: `GET /v1.1/{{project_id}}/job-exes`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    query    Cluster ID
  --current_page
    optional    string    query    Current page number.
  --id
    optional    string    query    Job execution object ID.
  --job_name
    optional    string    query    Job name.
  --page_size
    optional    string    query    Maximum number of jobs displayed on a page.
    
    Value range: 1 to 100
  --state
    optional    string    query    Job status code.
    
     - 1: Terminated
     - 2: Running
     - 3: Completed
     - 4: Abnormal
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud MRS ListExecuteJob/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud MRS ListExecuteJob/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "cluster_id": "value",
    "current_page": "value",
    "id": "value",
    "job_name": "value",
    "page_size": "value",
    "state": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud MRS ListExecuteJob/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  totalRecord
    integer    Total number of jobs in a list.
  job_executions.[N].id
    string    Job ID.
  job_executions.[N].create_at
    integer    Creation time, which is a 13-bit timestamp.
  job_executions.[N].update_at
    integer    Update time, which is a 13-bit timestamp.
  job_executions.[N].tenant_id
    string    Project ID. For details on how to obtain the project ID, see [Obtaining a Project ID](https://support.huaweicloud.com/en-us/api-mrs/mrs_02_0011.html).
  job_executions.[N].job_id
    string    Job ID.
  job_executions.[N].job_name
    string    Job name.
  job_executions.[N].start_time
    integer    Start time of job execution, which is a 13-bit timestamp.
  job_executions.[N].end_time
    integer    End time of job execution, which is a 13-bit timestamp.
  job_executions.[N].cluster_id
    string    Cluster ID of a job.
  job_executions.[N].group_id
    string    Group ID of a job.
  job_executions.[N].jar_path
    string    Path of the JAR or SQL file for program execution.
  job_executions.[N].input
    string    Path for inputting data.
  job_executions.[N].output
    string    Path for outputting data.
  job_executions.[N].job_log
    string    Address for storing job logs.
  job_executions.[N].job_type
    integer    Job type code.
    
     - 1: MapReduce
     - 2: Spark
     - 3: Hive Script
     - 4: HiveSQL (not supported currently)
     - 5: DistCp
     - 6: Spark Script
     - 7: Spark SQL (not supported in this API currently)
  job_executions.[N].file_action
    string    Data import and export.
  job_executions.[N].arguments
    string    Key parameter for program execution. The parameter is specified by the function of the user's program. MRS is only responsible for loading the parameter. This parameter can be empty.
  job_executions.[N].hql
    string    HiveQL statement.
  job_executions.[N].job_state
    integer    Job status code.
    
     - 1: Terminated
     - 2: Running
     - 3: Completed
     - 4: Abnormal
  job_executions.[N].job_final_status
    integer    Final job status.
    
     - 0: unfinished
     - 1: terminated due to an execution error
     - 2: executed successfully
     - 3: canceled
  job_executions.[N].hive_script_path
    string    Address of the Hive script.
  job_executions.[N].create_by
    string    User ID for creating jobs.
  job_executions.[N].finished_step
    integer    Number of completed steps.
  job_executions.[N].job_main_id
    string    Main ID of a job.
  job_executions.[N].job_step_id
    string    Step ID of a job.
  job_executions.[N].postpone_at
    integer    Delay time, which is a 13-bit timestamp.
  job_executions.[N].step_name
    string    Step name of a job.
  job_executions.[N].step_num
    integer    Number of steps.
  job_executions.[N].task_num
    integer    Number of tasks.
  job_executions.[N].update_by
    string    User ID for updating jobs.
  job_executions.[N].spend_time
    number    Duration of job execution (unit, second).
  job_executions.[N].step_seq
    integer    Step sequence of a job.
  job_executions.[N].progress
    string    Job execution progress.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job_executions": [
    {
      "arguments": "wordcount",
      "cluster_id": "2b460e01-3351-4170-b0a7-57b9dd5ffef3",
      "create_at": "1484641003707",
      "create_by": "3f99e3319a8943ceb15c584f3325d064",
      "end_time": null,
      "file_action": "",
      "finished_step": "0",
      "group_id": "669476bd-89d2-45aa-8f1a-872d16de377e",
      "hive_script_path": null,
      "hql": "",
      "id": "669476bd-89d2-45aa-8f1a-872d16de377e",
      "input": "s3a://jp-test1/input/",
      "jar_path": "s3a://jp-test1/program/hadoop-mapreduce-examples-2.4.1.jar",
      "job_final_status": "1",
      "job_id": "",
      "job_log": "s3a://jp-test1/joblogs/",
      "job_main_id": "",
      "job_name": "myfirstjob",
      "job_state": "2",
      "job_step_id": "",
      "job_type": "1",
      "output": "s3a://jp-test1/output/",
      "postpone_at": "1484641003174",
      "progress": "first progress",
      "spend_time": null,
      "start_time": "1484641003707",
      "step_name": "",
      "step_num": "0",
      "step_seq": "222",
      "task_num": "0",
      "tenant_id": "3f99e3319a8943ceb15c584f3325d064",
      "update_at": "1484641003707",
      "update_by": "3f99e3319a8943ceb15c584f3325d064"
    }
  ],
  "totalRecord": "14"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
