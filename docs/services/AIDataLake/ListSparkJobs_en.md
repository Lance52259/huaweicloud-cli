# ListSparkJobs

Query Spark under the workspace job list, This API is synchronous. Supports filtering by job ID, job name, job status, job type, creation time and other conditions, supports pagination query, returns job list data directly after successful call.

- Service: AIDataLake (AIDataLake)
- API Version: v2
- Request: `GET /v2/workspaces/{{workspace_id}}/spark-jobs`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --workspace_id
    required    string    path    **Parameter Description**: Workspace ID.
    **Constraints**: N/A.
    **Value Range**: Length is 1-36 characters, supports uppercase and lowercase English letters, numbers, and hyphens.
    **Default Value**: N/A.
  --create_time_after
    optional    integer    query    **Parameter Description**: Used for querying creation Jobs after this time point.
    **Constraints**: N/A.
    **Value Range**: Unix timestamp, in milliseconds, minimum value is 1764061598000.
    **Default Value**: N/A.
  --create_time_before
    optional    integer    query    **Parameter Description**: Used for querying creation Jobs before this time point.
    **Constraints**: N/A.
    **Value Range**: Unix timestamp, in milliseconds, minimum value is 1764061598000.
    **Default Value**: N/A.
  --create_user_id
    optional    string    query    **Parameter Description**: Spark Job creator ID, used to filter jobs created by specified users.
    **Constraints**: N/A.
    **Value Range**: Length is 1-256 characters.
    **Default Value**: N/A.
  --create_user_name
    optional    string    query    **Parameter Description**: Spark Job creator name,Used for exact filtering of jobs created by specified users.
    **Constraints**: N/A.
    **Value Range**: Length is 1-256 characters.
  --endpoint_name
    optional    string    query    **Parameter Description**: Endpoint name, used to specify the Spark job execution environment.
    **Constraints**: N/A.
    **Value Range**: Can only consist of lowercase English letters, numbers and hyphens, must start with a lowercase English letter and end with a lowercase English letter or number, with length of 1-63 characters.
    **Default Value**: N/A.
  --job_id
    optional    string    query    **Parameter Description**: Spark Job ID, used for exact query of specified job.
    **Constraints**: N/A.
    **Value Range**: Can only consist of uppercase English letters, lowercase English letters, numbers, underscores and hyphens, with length is 1-64 characters.
    **Default Value**: N/A.
  --job_type
    optional    string    query    **Parameter Description**: Job type, used to filter jobs by specified type.
    **Constraints**: N/A.
    **Value Range**: 
    - spark_jar_job：Spark jar job.
    - spark_python_job：Python Spark job.
    - spark_sql_scripting_job: SQL script job (reserved type).
    **Default Value**: N/A.
  --labels
    optional    string    query    **Parameter Description**: Job tags, used to filter jobs by tags. Supports multi-tag filtering, format is “key=value”, multiple tags separated by commas.
    **Constraints**: In the URL “=” needs to be escaped as “%3D”. For example: labels=k1%3Dv1，k2%3Dv2。
    **Value Range**: Length is1~1024characters.
    **Default Value**: N/A.
  --limit
    optional    integer    query    **Parameter Description**: Query record count, used for pagination.
    **Constraints**: N/A.
    **Value Range**: Integer between 1 and 100.
    **Default Value**: 10。
  --marker
    optional    string    query    **Parameter Description**: Job ID cursor position, used for pagination.
    **Constraints**: First query can be omitted or empty string, subsequent queries pass the next_marker value.
    **Value Range**: Uses UUID format, length is 36 characters, can only consist of uppercase English letters, lowercase English letters, numbers, underscores and hyphens.
    **Default Value**: N/A.
  --name
    optional    string    query    **Parameter Description**: Job name, used for fuzzy query of jobs.
    **Constraints**: N/A.
    **Value Range**: Length is0~128characters.
    **Default Value**: N/A.
  --page_reverse
    optional    boolean    query    **Parameter Description**: Whether to reverse pagination query. Default is false, meaning forward pagination.
    When set to true, queries the previous page data, needs to be used with the marker parameter.
  --states
    optional    array    query    **Parameter Description**: Spark Job status list, used to filter jobs by specified status.
    **Constraints**: Supports querying up to 10 statuses.
    **Value Range**: 
    - PENDING: Starting.
    - QUEUED：Queued.
    - RUNNING: Running.
    - CANCELING: Cancelling.
    - CANCELED: Cancelled.
    - FAILED: Execution failed.
    - SUCCEED: Execution succeeded.
    - QUEUED_TIMEOUT: Queue timeout.
    - RUNNING_TIMEOUT: Execution timeout.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud AIDataLake ListSparkJobs --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud AIDataLake ListSparkJobs --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "workspace_id": "value"
  },
  "query": {
    "create_time_after": 1,
    "create_time_before": 1,
    "create_user_id": "value",
    "create_user_name": "value",
    "endpoint_name": "value",
    "job_id": "value",
    "job_type": "value",
    "labels": "value",
    "limit": 1,
    "marker": "value",
    "name": "value",
    "page_reverse": true,
    "states": [
      "value1"
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud AIDataLake ListSparkJobs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  page_info
    string    **Parameter Description**: Pagination information, including previous page cursor, next page cursor, and current page record count.
  page_info.next_marker
    string    **Parameter Description**: Next page cursor, used to identify the starting position of the next page data. Empty means no more data.
    **Value Range**: Uses UUID format, length is 36 characters, e.g.: 6c98db52-cac2-4ff1-9a91-b7793e95557d.
  page_info.previous_marker
    string    **Parameter Description**: Previous page cursor, used to identify the starting position of the previous page data. Empty means the current page is the first page.
    **Value Range**: Uses UUID format, length is 36 characters.
  page_info.current_count
    integer    **Parameter Description**: Current page data count, used to identify the number of data returned on the current page.
    **Value Range**: Integer greater than or equal to 0, maximum 100.
  jobs.[N].job_id
    string    **Parameter Description**: Spark Job ID, used to uniquely identify the job.
    **Value Range**: Uses UUID format, length is 36 characters, e.g.: 80ceaaff-3cfc-4162-a56f-70031ea4fa91.
  jobs.[N].client_token
    string    **Parameter Description**: Spark Job transaction ID, used to prevent duplicate submissions.
    **Value Range**: Uses UUID format, length is 36 characters, e.g.: xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx.
  jobs.[N].name
    string    **Parameter Description**: Spark job name, used to identify the job.
    **Value Range**: Length is 1-128 characters.
  jobs.[N].endpoint_name
    string    **Parameter Description**: Endpoint name, used to specify the Spark job execution environment.
    **Value Range**: Can only consist of lowercase English letters, numbers and hyphens, must start with a lowercase English letter and end with a lowercase English letter or number, with length of 1-63 characters.
  jobs.[N].job_type
    string    **Parameter Description**: Job type, used to identify the job type.
    **Value Range**: 
    - spark_jar_job：Spark jar job.
    - spark_python_job：Python Spark job.
    - spark_sql_scripting_job: SQL script job (reserved type).
  jobs.[N].state
    string    **Parameter Description**: Spark Job status, used to identify the current execution status of the job.
    **Value Range**: 
    - PENDING: Starting.
    - QUEUED：Queued.
    - RUNNING: Running.
    - CANCELING: Cancelling.
    - CANCELED: Cancelled.
    - FAILED: Execution failed.
    - SUCCEED: Execution succeeded.
    - QUEUED_TIMEOUT: Queue timeout.
    - RUNNING_TIMEOUT: Execution timeout.
  jobs.[N].state_message
    string    **Parameter Description**: Job status message, displays relevant information when the job ends abnormally.
    **Value Range**: Length is 0-512 characters.
  jobs.[N].metric_statistics
    string    **Parameter Description**: Job metric information, including CPU and memory usage.
  jobs.[N].metric_statistics.current_cpu
    integer    **Parameter Description**: Current CPU usage, in millicores.
    **Value Range**: Greater than or equal to 1000.
  jobs.[N].metric_statistics.current_memory
    integer    **Parameter Description**: Current memory usage, in MB.
    **Value Range**: Greater than or equal to 1024.
  jobs.[N].metric_statistics.total_cu_seconds
    integer    **Parameter Description**: Estimated CU consumption in seconds (converted seconds, rounded to integer, e.g. 262).
  jobs.[N].retry_times
    integer    **Parameter Description**: Job retry count, used to record the number of retries after job failure.
    **Value Range**: Minimum value is 0.
  jobs.[N].create_time
    integer    **Parameter Description**: Job creation time, used to record the job submission time.
    **Value Range**: Unix timestamp, in milliseconds.
  jobs.[N].start_time
    integer    **Parameter Description**: Job start time, used to record the actual start time of job execution.
    **Value Range**: Unix timestamp, in milliseconds.
  jobs.[N].end_time
    integer    **Parameter Description**: Job end time, used to record the completion time of job execution.
    **Value Range**: Unix timestamp, in milliseconds.
  jobs.[N].create_user.user_id
    string    **Parameter Description**: User ID for job creation, used to identify the job creator.
    **Value Range**: Length is 1-256 characters.
  jobs.[N].create_user.user_name
    string    **Parameter Description**: User name for job creation, used to identify the job creator.
    **Value Range**: Length is 1-256 characters.
  jobs.[N].log_url
    string    **Parameter Description**: Log archive path OBS URL, used to view job execution logs.
    **Value Range**: OBS URL format, length is1~1024characters.
  jobs.[N].spark_config.{*}
    string    Custom Spark configuration of the job. Sensitive items are masked. Keys are Spark configuration names (for example, spark.executor.memory), and both keys and values are strings of up to 10240 characters.
  jobs.[N].labels.[N].key
    string    **Parameter Description**: Tag key, used to identify the unique key name of the tag.
    **Constraints**: N/A.
    **Value Range**: Length is 1-128 characters.
    **Default Value**: N/A.
  jobs.[N].labels.[N].value
    string    **Parameter Description**: Tag value, used to identify the specific value of the tag.
    **Constraints**: N/A.
    **Value Range**: Length is 1-512 characters.
    **Default Value**: N/A.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "jobs": [
    {
      "client_token": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx",
      "create_time": 1698776400000,
      "create_user": {
        "user_id": "user123",
        "user_name": "admin"
      },
      "end_time": 1698776700000,
      "endpoint_name": "my-spark-endpoint",
      "job_id": "80ceaaff-3cfc-4162-a56f-70031ea4fa91",
      "job_type": "spark_jar_job",
      "log_url": "obs://zdf-test/aidatalake/workspace_52edbbd3/spark/endpoint_b242c856/jobs/logs/2026_04_27/80ceaaff-3cfc-4162-a56f-70031ea4fa91/spark.log",
      "name": "spark-job-example",
      "retry_times": 1,
      "start_time": 1698776450000,
      "state": "SUCCEED"
    },
    {
      "client_token": "yyyyyyyy-yyyy-yyyy-yyyy-yyyyyyyyyyyy",
      "create_time": 1698776500000,
      "create_user": {
        "user_id": "user456",
        "user_name": "developer"
      },
      "end_time": 1698776700000,
      "endpoint_name": "my-spark-endpoint",
      "job_id": "1ee7d9db-90ec-4b71-89b8-0de936dade77",
      "job_type": "spark_python_job",
      "log_url": "obs://zdf-test/aidatalake/workspace_52edbbd3/spark/endpoint_b242c856/jobs/logs/2026_04_27/1ee7d9db-90ec-4b71-89b8-0de936dade77/spark.log",
      "name": "spark-python-job",
      "retry_times": 1,
      "start_time": 1698776550000,
      "state": "SUCCEED"
    }
  ],
  "page_info": {
    "current_count": 2,
    "next_marker": "1ee7d9db-90ec-4b71-89b8-0de936dade77"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
