# ShowJobExeListNew

This API is used to query the job list in a specified MRS cluster.

- Service: MRS (MRS)
- API Version: v2
- Request: `GET /v2/{{project_id}}/clusters/{{cluster_id}}/job-executions`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    Cluster ID. For details on how to obtain the cluster ID, see [Obtaining the Cluster ID](https://support.huaweicloud.com/en-us/api-mrs/mrs_02_0091.html).
  --job_id
    optional    string    query    Job ID. The value can contain 1 to 36 characters. Only letters, digits, and hyphens (-) are allowed.
  --job_name
    optional    string    query    Job name. It contains 1 to 36 characters. Only letters, digits, hyphens (-), and underscores (_) are allowed.
  --job_result
    optional    string    query    Execution result of a job.
     - FAILED The job fails to be executed.
     - KILLED: The job is manually terminated during execution.
     - UNDEFINED: The job is being executed.
     - SUCCEEDED: The job has been successfully executed.
  --job_state
    optional    string    query    Execution status of a job.
     - FAILED: The job fails to be executed.
     - KILLED: The job is terminated.
     - NEW: The job is created.
     - NEW_SAVING: The job has been created and is being saved.
     - SUBMITTED: The job is submitted.
     - ACCEPTED: The job is accepted.
     - RUNNING: The job is running.
     - FINISHED: The job is completed.
  --job_type
    optional    string    query    Job type.
    - MapReduce
    - SparkSubmit: Select SparkSubmit to query SparkPython jobs.
    - HiveScript
    - HiveSql
    - DistCp, importing and exporting data
    - SparkScript
    - SparkSql
    - Flink
  --limit
    optional    string    query    Number of records displayed on each page in the returned result. The default value is **10**.
  --offset
    optional    string    query    Offset from which the job list starts to be queried. The default value is 1.
  --queue
    optional    string    query    Name of the resource queue type used by a job. The value is a string of 1 to 64 characters consisting of only digits, letters, hyphens (-), and underscores (_).
  --sort_by
    optional    string    query    Ranking mode of returned results. The default value is **desc**.
    - asc: indicates that the returned results are ranked in ascending order.
    - desc: indicates that the returned results are ranked in descending order.
  --submitted_time_begin
    optional    integer    query    UTC timestamp after which a job is submitted, in milliseconds. For example, 1562032041362.
  --submitted_time_end
    optional    integer    query    UTC timestamp before which a job is submitted, in milliseconds. For example, 1562032041362.
  --user
    optional    string    query    Username, which consists of only 1 to 32 letters, digits, hyphens (-), underscores (_), and periods (.). It cannot start with a digit.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud MRS ShowJobExeListNew/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud MRS ShowJobExeListNew/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  },
  "query": {
    "job_id": "value",
    "job_name": "value",
    "job_result": "value",
    "job_state": "value",
    "job_type": "value",
    "limit": "value",
    "offset": "value",
    "queue": "value",
    "sort_by": "value",
    "submitted_time_begin": 1,
    "submitted_time_end": 1,
    "user": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud MRS ShowJobExeListNew/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 202) fields:

```text
  job_list.[N].app_id
    string    Actual job ID.
  job_list.[N].arguments
    string    Running parameters.
  job_list.[N].elapsed_time
    integer    Running duration of a job. The unit is millisecond.
  job_list.[N].finished_time
    integer    Time when a job is completed. The unit is millisecond.
  job_list.[N].job_id
    string    Job ID.
  job_list.[N].job_name
    string    Job name. It contains 1 to 64 characters. Only letters, digits, hyphens (-), and underscores (_) are allowed.
  job_list.[N].job_progress
    number    Job execution progress.
  job_list.[N].job_result
    string    Final result of a job.
    - FAILED: The job fails to be executed.
    - KILLED: The job is manually terminated during execution.
    - UNDEFINED: The job is being executed.
    - SUCCEEDED: The job has been successfully executed.
  job_list.[N].job_state
    string    Execution status of a job.
    
    - FAILED: The job fails to be executed.
    - KILLED: The job is terminated.
    - NEW: The job is created.
    - NEW_SAVING: The job has been created and is being saved.
    - SUBMITTED: The job is submitted.
    - ACCEPTED: The job is accepted.
    - RUNNING: The job is running.
    - FINISHED: The job is completed.
  job_list.[N].job_type
    string    Type of a job.
    
    - MapReduce
    - SparkSubmit: Select SparkSubmit when querying SparkPython jobs.
    - HiveScript
    - HiveSql
    - DistCp, importing and exporting data
    - SparkScript
    - SparkSql
    - Flink
  job_list.[N].launcher_id
    string    Actual job ID.
  job_list.[N].properties
    string    Configuration parameter, which is used to configure **-d** parameters. The parameter contains a maximum of 2,048 characters. It cannot contain special characters ><|'`&!\\ but can be left blank.
  job_list.[N].queue
    string    Type of the resource queue used by a job.
  job_list.[N].started_time
    integer    Start time to run a job. The unit is millisecond.
  job_list.[N].submitted_time
    integer    Time when a job is submitted. The unit is millisecond.
  job_list.[N].tracking_url
    string    URL for accessing logs. Currently, only SparkSubmit jobs support this parameter.
    
    This parameter accesses the Yarn Web UI via the EIP bound to the cluster. If the EIP is unbound from the cluster on the VPC console, the MRS service data is not updated in a timely manner and the access fails. In this case, you can bind the EIP to the cluster again to rectify the fault.
  job_list.[N].user
    string    Name of the user who submits a job.
  total_record
    integer    Total record.
```

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "job_list": [
    {
      "arguments": "[--class, --driver-memory, --executor-cores, --master, yarn-cluster, s3a://obs-test/hadoop-mapreduce-examples-3.1.1.jar, dddd]",
      "elapsed_time": 0,
      "finished_time": 0,
      "job_id": "981374c1-85da-44ee-be32-edfb4fba776c",
      "job_name": "SparkSubmitTset",
      "job_progress": 0,
      "job_result": "UNDEFINED",
      "job_state": "ACCEPTED",
      "job_type": "SparkSubmit",
      "launcher_id": "application_1564622673393_0613",
      "properties": {},
      "queue": "default",
      "started_time": 0,
      "submitted_time": 1564714763119,
      "user": "xxxx"
    },
    {
      "arguments": "[--conf, yujjsjhe, --driver-memory, yueujdjjd, --master,\nyarn-cluster,\ns3a://obs-test/hadoop-mapreduce-examples-3.1.1.jar]",
      "elapsed_time": 0,
      "finished_time": 0,
      "job_id": "c54c8aa0-c277-4f83-8acc-521d85cfa32b",
      "job_name": "SparkSubmitTset2",
      "job_progress": 0,
      "job_result": "UNDEFINED",
      "job_state": "ACCEPTED",
      "job_type": "SparkSubmit",
      "launcher_id": "application_1564622673393_0611",
      "properties": {},
      "queue": "default",
      "started_time": 0,
      "submitted_time": 1564714020099,
      "user": "xxxx"
    }
  ],
  "total_record": 2
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "0166",
  "error_msg": "Failed to query the job list"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
