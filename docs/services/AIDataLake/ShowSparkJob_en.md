# ShowSparkJob

View the specified Spark job details, This API is synchronous. Includes complete information such as job ID, job name, job status, job configuration, resource configuration, image configuration, etc. Returns job details directly after successful call.

- Service: AIDataLake (AIDataLake)
- API Version: v2
- Request: `GET /v2/workspaces/{{workspace_id}}/spark-jobs/{{job_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --job_id
    required    string    path    **Parameter Description**: Spark Job ID, used to uniquely identify the job.
    **Constraints**: N/A.
    **Value Range**: Can only consist of English letters, numbers, underscores and hyphens, with length is 1-64 characters.
    **Default Value**: N/A.
  --workspace_id
    required    string    path    **Parameter Description**: Workspace ID.
    **Constraints**: N/A.
    **Value Range**: Length is 1-36 characters, supports uppercase and lowercase English letters, numbers, and hyphens.
    **Default Value**: N/A.
```

## Examples

```bash
hcloud AIDataLake ShowSparkJob --cli-profile=profileName --job_id=value --workspace_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  job_id
    string    **Parameter Description**: Spark Job ID, used to uniquely identify the job.
    **Value Range**: Uses UUID format, length is 36 characters, e.g.: 80ceaaff-3cfc-4162-a56f-70031ea4fa91.
  client_token
    string    **Parameter Description**: Spark Job transaction ID, used to prevent duplicate submissions.
    **Value Range**: Uses UUID format, length is 36 characters, e.g.: xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx.
  name
    string    **Parameter Description**: Spark job name, used to identify the job.
    **Value Range**: Length is 1-128 characters.
  endpoint_name
    string    **Parameter Description**: Endpoint name, used to specify the Spark job execution environment.
    **Value Range**: Can only consist of lowercase English letters, numbers and hyphens, must start with a lowercase English letter and end with a lowercase English letter or number, with length of 1-63 characters.
  catalog_name
    string    **Parameter Description**: Catalog name, used to specify the data catalog used by the job.
    **Value Range**: Length is 1-128 characters.
  job_agency
    string    **Parameter Description**: Custom agency name, used for job operations on OBS objects, log dumping, DLI metadata access, etc.
    **Value Range**: Length is 1-64 characters.
  state
    string    **Parameter Description**: Spark Job status, used to identify the current execution status of the job.
    **Value Range**: 
    - PENDING: Starting.
    - QUEUED：Queued.
    - RUNNING: Running.
    - CANCELING: Cancelling.
    - CANCELED: Cancelled.
    - FAILED: Execution failed.
    - QUEUED_TIMEOUT: Queue timeout.
    - RUNNING_TIMEOUT: Execution timeout.
    - SUCCEED: Execution succeeded.
  state_message
    string    **Parameter Description**: Job status message, displays relevant information when the job ends abnormally.
    **Value Range**: Length is 0-512 characters.
  job_config
    string    **Parameter Description**: Job configuration information, including job type, entry parameters, dependency packages, etc.
  job_config.type
    string    -
  job_config.main_class
    string    **Parameter Description**: Spark Jar job entry class, used to specify the main class name.
    **Value Range**: Complete Java class path format, e.g.: com.example.SparkJob.
  job_config.main_args.[N]
    array<string>    **Parameter Description**: Spark Jar job entry class parameter list, used to pass job execution parameters.
  job_config.main_jar
    string    **Parameter Description**: Spark Jar job main class Jar package OBS path, used to specify the main Jar package.
    **Value Range**: OBS URL format, length is 1-1024 characters, e.g.: obs://bucket/jars/spark-job.jar。
  job_config.dependency_jars.[N]
    array<string>    **Parameter Description**: Dependency Jar list, used to specify the OBS path of Jar packages that Spark jobs depend on.
  job_config.dependency_files.[N]
    array<string>    **Parameter Description**: Dependency file list, used to specify the OBS path of files that Spark jobs depend on.
  job_config.dependency_archives.[N]
    array<string>    **Parameter Description**: Dependency archive list, used to specify the OBS path of archives that Spark jobs depend on.
  job_config.dependency_py_files.[N]
    array<string>    **Parameter Description**: Dependency Python file list, used to specify the OBS path of Python packages that Spark jobs depend on.
  job_config.main_python_file
    string    **Parameter Description**: Main Python file path, used to specify Python Spark job main file OBS path.
    **Value Range**: OBS URL format, length is 1-512 characters, e.g.: obs://bucket/pyspark/pySpark_udf_python.py.
  job_config.main_args.[N]
    array<string>    **Parameter Description**: Spark Python job entry class parameter list, used to pass job execution parameters.
  job_config.dependency_jars.[N]
    array<string>    **Parameter Description**: Dependency Jar list, used to specify the OBS path of Jar packages that Spark jobs depend on.
  job_config.dependency_files.[N]
    array<string>    **Parameter Description**: Dependency file list, used to specify the OBS path of files that Spark jobs depend on.
  job_config.dependency_archives.[N]
    array<string>    **Parameter Description**: Dependency archive list, used to specify the OBS path of archives that Spark jobs depend on.
  job_config.dependency_py_files.[N]
    array<string>    **Parameter Description**: Dependency Python file list, used to specify the OBS path of Python packages that Spark jobs depend on.
  job_config.sql_scripting_file
    string    **Parameter Description**: Spark Script SQL script file OBS path for SQL type jobs, used to specify the SQL script for job execution.
    **Value Range**: OBS URL format, length is 1-1024 characters, e.g.: obs://bucket/sparksql/script.sql。
  job_config.sql_scripting_parameters.[N].key
    string    **Parameter Description**: Placeholder key, used to identify the parameter name in SQL scripts.
    **Value Range**: Length is 1-128 characters.
  job_config.sql_scripting_parameters.[N].value
    string    **Parameter Description**: Placeholder value, used to pass the actual parameter value to SQL scripts. Different data type formats are as follows:
    - STRING: String, e.g.: “xxx”.
    - DECIMAL: Fixed-point number, e.g.: “12.1”.
    - INTEGER: Integer, e.g.: “13”.
    - DATE: Date timestamp, e.g.: “1779188276372”.
    - TIMESTAMP: Timestamp, e.g.: “1779188276372”.
    **Value Range**: Length is 1-512 characters.
  job_config.sql_scripting_parameters.[N].value_type
    string    **Parameter Description**: Placeholder type, used to identify the data type of the placeholder value.
    **Constraints**: N/A.
    **Value Range**: 
      - STRING: String type.
      - DECIMAL: Fixed-point number type.
      - INTEGER: Integer type.
      - DATE: Date type.
      - TIMESTAMP: Timestamp type.
    **Default Value**: STRING。
  job_config.dependency_jars.[N]
    array<string>    **Parameter Description**: Dependency Jar list, used to specify the OBS path of Jar packages that Spark jobs depend on.
  job_config.sql_scripting_result_to_obs
    boolean    **Parameter Description**: Whether SQL script results are written to OBS, used to control the output method of query results.
    **Value Range**: 
    - true: Results written to OBS.
    - false: Results not written to OBS.
  job_config.result.result_format
    string    **Parameter Description**: Query SQL result format, used to specify the output format of result data.
    **Value Range**: Supports CSV format.
  job_config.result.result_path
    string    **Parameter Description**: Query SQL result OBS path, used to specify the storage location of result data.
    **Value Range**: OBS URL format, length is 1-1024 characters, e.g.: obs://bucket/results/result.csv.
  resource_config
    string    **Parameter Description**: Resource configuration information, including Driver and Executor resource configuration.
  resource_config.driver_resource_spec
    string    **Parameter Description**: Driver resource configuration, including CPU, memory, disk, etc.
  resource_config.driver_resource_spec.cpu
    integer    **Parameter Description**: CPU millicores, used to specify Driver or Executor CPU resources.
    **Value Range**: Minimum value is 1,Default value is 1000.
  resource_config.driver_resource_spec.memory
    integer    **Parameter Description**: Memory size, used to specify Driver or Executor memory resources.
    **Value Range**: Unit is MB, minimum value is 1. Default value is 4096.
  resource_config.driver_resource_spec.disk
    integer    **Parameter Description**: Local disk size, used to specify Driver or Executor local disk capacity.
    **Value Range**: Unit is GB, minimum value is 0.
  resource_config.executor_resource_spec
    string    **Parameter Description**: Executor resource configuration, including CPU, memory, disk, etc.
  resource_config.executor_resource_spec.cpu
    integer    **Parameter Description**: CPU millicores, used to specify Driver or Executor CPU resources.
    **Value Range**: Minimum value is 1,Default value is 1000.
  resource_config.executor_resource_spec.memory
    integer    **Parameter Description**: Memory size, used to specify Driver or Executor memory resources.
    **Value Range**: Unit is MB, minimum value is 1. Default value is 4096.
  resource_config.executor_resource_spec.disk
    integer    **Parameter Description**: Local disk size, used to specify Driver or Executor local disk capacity.
    **Value Range**: Unit is GB, minimum value is 0.
  resource_config.executor_number
    integer    **Parameter Description**: Spark Maximum executor count for the job, used for dynamic resource allocation.
    **Value Range**: Integer greater than 0.
    When configuring "executor_number", indicates dynamic resource allocation is enabled: spark.dynamicAllocation.enabled=true,spark.dynamicAllocation.minExecutor=1,spark.dynamicAllocation.maxExecutors=executor_number,spark.dynamicAllocation.initialExecutors=1. To modify the above parameters, use the properties field to set Spark-related parameters.
  restore_strategy
    string    **Parameter Description**: Execution and recovery strategy configuration, including retry count and interval, etc.
  restore_strategy.max_retry
    integer    **Parameter Description**: Maximum retry count, used to control automatic retry after job failure.
    **Value Range**: Greater than 0 means failure retry is enabled, 0 means retry is not enabled.
  restore_strategy.retry_delay
    integer    **Parameter Description**: Retry interval, used to specify the wait time between each retry.
    **Value Range**: Unit is seconds, default value is 30 seconds.
  restore_strategy.queued_timeout
    integer    **Parameter Description**: Queue timeout, used to specify the maximum wait time after job submission.
    **Value Range**: Unit is minutes, default value is 180 minutes, minimum is 10 minutes, maximum is 180 minutes. If the job has not started running after this time, the job fails.
  restore_strategy.running_timeout
    integer    **Parameter Description**: Execution timeout, used to specify the maximum execution duration.
    **Value Range**: Unit is minutes, default value is -1 (unlimited), minimum is 10 minutes, maximum is 525600 minutes (10 years). If the job has not finished after this time, the job will be cancelled and marked as failed.
  spark_config.{*}
    string    **Parameter Description**: User-defined Spark parameter configuration.
    **Value Range**: Length is 0-1024 characters.
  metric_statistics
    string    **Parameter Description**: Job metric information, including CPU and memory usage.
  metric_statistics.current_cpu
    integer    **Parameter Description**: Current CPU usage, in millicores.
    **Value Range**: Greater than or equal to 1000.
  metric_statistics.current_memory
    integer    **Parameter Description**: Current memory usage, in MB.
    **Value Range**: Greater than or equal to 1024.
  metric_statistics.total_cu_seconds
    integer    **Parameter Description**: Estimated CU consumption in seconds (converted seconds, rounded to integer, e.g. 262).
  logging_config
    string    **Parameter Description**: Log configuration information, including Driver and Executor log level configuration.
  logging_config.driver_root_logger_level
    string    **Parameter Description**: Driver root log level, used to control the overall log output level of the Driver.
  logging_config.driver_root_logger_level
    string    **Parameter Description**: Log level configuration, used to control log output verbosity.
    **Constraints**: N/A.
    **Value Range**: 
    - DEBUG: Debug level.
    - TRACE: Trace level.
    - WARN: Warning level.
    - INFO: Information level.
    - ERROR: Error level.
    **Default Value**: INFO。
  logging_config.driver_loggers_level_of_class.[N].logger_name
    string    **Parameter Description**: Log class name, used to specify the class that needs log level configuration.
    **Value Range**: Complete class path format, e.g.: com.aaa.bbb.ccc. Length is 1-512 characters.
  logging_config.driver_loggers_level_of_class.[N].logger_level
    string    **Parameter Description**: Log level, used to control the log output level of this class.
  logging_config.driver_loggers_level_of_class.[N].logger_level
    string    **Parameter Description**: Log level configuration, used to control log output verbosity.
    **Constraints**: N/A.
    **Value Range**: 
    - DEBUG: Debug level.
    - TRACE: Trace level.
    - WARN: Warning level.
    - INFO: Information level.
    - ERROR: Error level.
    **Default Value**: INFO。
  logging_config.executor_root_logger_level
    string    **Parameter Description**: Executor root log level, used to control the overall log output level of the Executor.
  logging_config.executor_root_logger_level
    string    **Parameter Description**: Log level configuration, used to control log output verbosity.
    **Constraints**: N/A.
    **Value Range**: 
    - DEBUG: Debug level.
    - TRACE: Trace level.
    - WARN: Warning level.
    - INFO: Information level.
    - ERROR: Error level.
    **Default Value**: INFO。
  logging_config.executor_loggers_level_of_class.[N].logger_name
    string    **Parameter Description**: Log class name, used to specify the class that needs log level configuration.
    **Value Range**: Complete class path format, e.g.: com.aaa.bbb.ccc. Length is 1-512 characters.
  logging_config.executor_loggers_level_of_class.[N].logger_level
    string    **Parameter Description**: Log level, used to control the log output level of this class.
  logging_config.executor_loggers_level_of_class.[N].logger_level
    string    **Parameter Description**: Log level configuration, used to control log output verbosity.
    **Constraints**: N/A.
    **Value Range**: 
    - DEBUG: Debug level.
    - TRACE: Trace level.
    - WARN: Warning level.
    - INFO: Information level.
    - ERROR: Error level.
    **Default Value**: INFO。
  image
    string    **Parameter Description**: Image configuration information, including image URL and version information.
  image.image_id
    string    **Parameter Description**: Image ID, uniquely identifying the Spark job image.
    **Value Range**: Length is 1-128 characters.
  image.image_version_id
    string    **Parameter Description**: Image version, specifying the version number of the image.
    **Value Range**: Length is 1-64 characters.
  image.release_version
    string    **Parameter Description**: Spark job version information (AIDalake.xxx (Sparkx.xx.x,JRExx.x))。
    **Value Range**: Length is 1-512 characters.
  image.image_version_type
    string    **Parameter Description**: Spark job image version type.
    **Value Range**: 
    - STABLE: Stable.
    - RECOMMEND: Recommended.
    - BETA: Beta.
  retry_times
    integer    **Parameter Description**: Job retry count, used to record the number of retries after job failure.
    **Value Range**: Minimum value is 0.
  labels.[N].key
    string    **Parameter Description**: Tag key, used to identify the tag name.
    **Value Range**: Length is 1-128 characters.
  labels.[N].value
    string    **Parameter Description**: Tag value, used to identify the specific content of the tag.
    **Value Range**: Length is 0-512 characters.
  create_time
    integer    **Parameter Description**: Job creation time, used to record the job submission time.
    **Value Range**: Unix timestamp, in milliseconds.
  start_time
    integer    **Parameter Description**: Job start time, used to record the actual start time of job execution.
    **Value Range**: Unix timestamp, in milliseconds.
  end_time
    integer    **Parameter Description**: Job end time, used to record the completion time of job execution.
    **Value Range**: Unix timestamp, in milliseconds.
  create_user.user_id
    string    **Parameter Description**: User ID for job creation, used to identify the job creator.
    **Value Range**: Length is 1-256 characters.
  create_user.user_name
    string    **Parameter Description**: User name for job creation, used to identify the job creator.
    **Value Range**: Length is 1-256 characters.
  log_url
    string    **Parameter Description**: Log archive path OBS URL, used to view job execution logs.
    **Value Range**: OBS URL format, length is1~1024characters.
  description
    string    **Parameter Description**: Spark Job description information, used to explain the job purpose.
    **Value Range**: Length is 0-512 characters.
  shared_spark_ui.url
    string    **Parameter Description**: Shared link credential.
    **Constraints**: N/A.
    **Value Range**: Shared URL format, length is 1-1024 characters.
    **Default Value**: N/A.
  shared_spark_ui.expired_at
    integer    **Parameter Description**: Expiration timestamp; the shared link is unavailable after this time, in milliseconds.
    **Constraints**: Millisecond timestamp.
    **Value Range**: N/A.
    **Default Value**: N/A.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "catalog_name": "my_catalog",
  "client_token": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx",
  "create_time": 1698776400000,
  "create_user": {
    "user_id": "user123",
    "user_name": "admin"
  },
  "description": "Spark job example.",
  "end_time": 1698776700000,
  "endpoint_name": "my-spark-endpoint",
  "image": {
    "image_id": "spark-image-01",
    "image_version_id": "v3.3.1-hw"
  },
  "job_agency": "my_agency",
  "job_config": {
    "dependency_jars": [
      "obs://my-bucket/jars/utils-1.0.jar"
    ],
    "main_args": [
      "--input",
      "obs://my-bucket/input",
      "--output",
      "obs://my-bucket/output"
    ],
    "main_class": "com.example.SparkJobDriver",
    "main_jar": "obs://my-bucket/jars/spark-job-1.0.jar",
    "type": "spark_jar_job"
  },
  "job_id": "80ceaaff-3cfc-4162-a56f-70031ea4fa91",
  "labels": [
    {
      "key": "env",
      "value": "production"
    },
    {
      "key": "team",
      "value": "data-team"
    }
  ],
  "log_url": "obs://zdf-test/aidatalake/workspace_52edbbd3/spark/endpoint_b242c856/jobs/logs/2026_04_27/80ceaaff-3cfc-4162-a56f-70031ea4fa91/spark.log",
  "logging_config": {
    "driver_root_logger_level": "INFO",
    "executor_root_logger_level": "INFO"
  },
  "metric_statistics": {
    "current_cpu": 2000,
    "current_memory": 4096,
    "total_cu_seconds": 379
  },
  "name": "spark-jar-job-example",
  "resource_config": {
    "driver_resource_spec": {
      "cpu": 2000,
      "memory": 4096
    },
    "executor_number": 2,
    "executor_resource_spec": {
      "cpu": 4000,
      "disk": 20,
      "memory": 8192
    }
  },
  "restore_strategy": {
    "max_retry": 3,
    "queued_timeout": 180,
    "retry_delay": 30,
    "running_timeout": 720
  },
  "retry_times": 1,
  "shared_spark_ui": {
    "expired_at": 1698780000000,
    "url": "https://xxx.region.myhuaweicloud.com/v2/workspaces/{workspace_id}/spark-jobs/{job_id}/shared-spark-ui?token=xxx"
  },
  "start_time": 1698776450000,
  "state": "SUCCEED",
  "state_message": ""
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "AIDataLake.01011001",
  "error_msg": "Invalid parameter name",
  "solution_msg": "Please check the input parameters according to the documentation(name for spark job)."
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "AIDataLake.01011003",
  "error_msg": "auth token not exists in header",
  "solution_msg": "Please check if auth token is included in the request header."
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "AIDataLake.01011005",
  "error_msg": "current account has no permission",
  "solution_msg": "Please connect administrators to add permission."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
