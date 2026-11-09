# RunSparkJob

Start Spark Job, this API is asynchronous. Supports Spark Jar jobs, Python jobs and SQL Script job. After calling this API, the job will be submitted to the queue for execution. After returning the job ID, you need to query the job status API to confirm whether the job started successfully. For querying job status, see[Show Spark Job State](ShowSparkJobState.xml)。


- Service: AIDataLake (AIDataLake)
- API Version: v2
- Request: `POST /v2/workspaces/{{workspace_id}}/spark-jobs`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Client-Token
    optional    string    header    **Parameter Description**: Service transaction ID, used for tracing and preventing duplicate submissions.
    **Constraints**: N/A.
    **Value Range**: Uses UUID format, length is 36 characters.
    **Default Value**: N/A.
  --workspace_id
    required    string    path    **Parameter Description**: Workspace ID.
    **Constraints**: N/A.
    **Value Range**: Length is 1-36 characters, supports uppercase and lowercase English letters, numbers, and hyphens.
    **Default Value**: N/A.
  --endpoint_name
    required    string    body    **Parameter Description**: Endpoint name, used to specify the Spark job execution environment.
    **Constraints**: N/A.
    **Value Range**: Can only consist of lowercase English letters, numbers and hyphens, must start with a lowercase English letter and end with a lowercase English letter or number, with length of 1-63 characters.
    **Default Value**: N/A.
  --job_config
    required    string    body    **Parameter Description**: Job configuration parameters, used to specify Spark job type and execution parameters. Based on job type automatically selects the corresponding parameter structure: spark_jar_job corresponds to SparkJarParameter, spark_python_job corresponds to SparkPyParameter, spark_sql_scripting_job corresponds to SparkSqlScriptParameter.
    **Constraints**: N/A.
  --job_config.main_python_file
    required    string    body    **Parameter Description**: Main Python file path, used to specify Python Spark job main file OBS path.
    **Constraints**: N/A.
    **Value Range**: Length is 1-512 characters, in OBS path format, e.g.: “obs://bucket/pyspark/pySpark_udf_python.py”。
    **Default Value**: N/A.
  --job_config.sql_scripting_file
    required    string    body    **Parameter Description**: SQL script file path, used to specify Spark Script SQL job script file OBS path.
    **Constraints**: N/A.
    **Value Range**: Length is 1-512 characters, in OBS path format, e.g.: “obs://bucket/sparksqlscript/script.sql”。
    **Default Value**: N/A.
  --job_config.type
    required    string    body    -
  --name
    required    string    body    **Parameter Description**: Spark job name, used to identify the job.
    **Constraints**: N/A.
    **Value Range**: Length is 1-128 characters.
    **Default Value**: N/A.
  --catalog_name
    optional    string    body    **Parameter Description**: Catalog name, used to specify the data catalog used by the job.
    **Constraints**: N/A.
    **Value Range**: Length does not exceed 128 characters.
    **Default Value**: N/A.
  --description
    optional    string    body    **Parameter Description**: Spark Job description information, used to explain the job purpose.
    **Constraints**: N/A.
    **Value Range**: Length is 1-512 characters.
    **Default Value**: N/A.
  --image.image_id
    optional    string    body    **Parameter Description**: Image ID, used to specify Spark job image.
    **Constraints**: N/A.
    **Value Range**: Length is2~64characters.
    **Default Value**: N/A.
  --image.image_version_id
    optional    string    body    **Parameter Description**: Image version, used to specify Spark job image version.
    **Constraints**: N/A.
    **Value Range**: Length is2~64characters.
    **Default Value**: N/A.
  --job_agency
    optional    string    body    **Parameter Description**: Custom agency name, used for job operations on OBS objects, log dumping, DLI metadata access, etc.
    **Constraints**: N/A.
    **Value Range**: Length is 1-64 characters.
    **Default Value**: N/A.
  --job_config.dependency_archives.[N]
    optional    array<string>    body    **Parameter Description**: Dependency archive list, used to specify the OBS path of archives that Spark jobs depend on.
    **Constraints**: The number of dependency archive packages cannot exceed 100.
  --job_config.dependency_archives.[N]
    optional    array<string>    body    **Parameter Description**: Dependency archive list, used to specify the OBS path of archives that Spark jobs depend on.
    **Constraints**: The number of dependency archive packages cannot exceed 100.
  --job_config.dependency_files.[N]
    optional    array<string>    body    **Parameter Description**: Dependency file list, used to specify the OBS path of files that Spark jobs depend on.
    **Constraints**: The number of dependency files cannot exceed 100.
  --job_config.dependency_files.[N]
    optional    array<string>    body    **Parameter Description**: Dependency file list, used to specify the OBS path of files that Spark jobs depend on.
    **Constraints**: The number of dependency files cannot exceed 100.
  --job_config.dependency_jars.[N]
    optional    array<string>    body    **Parameter Description**: Dependency Jar list, used to specify the OBS path of Jar packages that Spark jobs depend on.
    **Constraints**: The number of dependency Jar packages cannot exceed 100.
  --job_config.dependency_jars.[N]
    optional    array<string>    body    **Parameter Description**: Dependency Jar list, used to specify the OBS path of Jar packages that Spark jobs depend on.
    **Constraints**: The number of dependency Jar packages cannot exceed 100.
  --job_config.dependency_jars.[N]
    optional    array<string>    body    **Parameter Description**: Dependency Jar list, used to specify the OBS path of Jar packages that Spark jobs depend on.
    **Constraints**: The number of dependency Jar packages cannot exceed 100.
  --job_config.dependency_py_files.[N]
    optional    array<string>    body    **Parameter Description**: Dependency Python file list, used to specify the OBS path of Python packages that Spark jobs depend on.
    **Constraints**: The number of dependency Python files cannot exceed 100.
  --job_config.dependency_py_files.[N]
    optional    array<string>    body    **Parameter Description**: Dependency Python file list, used to specify the OBS path of Python packages that Spark jobs depend on.
    **Constraints**: The number of dependency Python files cannot exceed 100.
  --job_config.main_args.[N]
    optional    array<string>    body    **Parameter Description**: Main class parameter list, used to pass to Spark Jar job entry class parameters. Multiple parameters are space-separated.
    **Constraints**: The number of parameters cannot exceed 100.
  --job_config.main_args.[N]
    optional    array<string>    body    **Parameter Description**: Main class parameter list, used to pass to Python Spark job parameters. Multiple parameters are space-separated.
    **Constraints**: The number of parameters cannot exceed 100.
  --job_config.main_class
    optional    string    body    **Parameter Description**: Main class name, used to specify Spark Jar job entry class.
    **Constraints**: N/A.
    **Value Range**: Length is 1-512 characters.
    **Default Value**: N/A.
  --job_config.main_jar
    optional    string    body    **Parameter Description**: Main Jar package path, used to specify Spark Jar job main class Jar package OBS path. When job type is "spark_jar_job", this parameter is required.
    **Constraints**: N/A.
    **Value Range**: Length is 1-512 characters, in OBS path format, e.g.: “obs://bucket_name/path/to/jar.jar”。
    **Default Value**: N/A.
  --job_config.sql_scripting_parameters.[N].key
    optional    string    body    **Parameter Description**: Placeholder key, used to identify the parameter name in SQL scripts.
    **Value Range**: Length is 1-128 characters.
  --job_config.sql_scripting_parameters.[N].value
    optional    string    body    **Parameter Description**: Placeholder value, used to pass the actual parameter value to SQL scripts. Different data type formats are as follows:
    - STRING: String, e.g.: “xxx”.
    - DECIMAL: Fixed-point number, e.g.: “12.1”.
    - INTEGER: Integer, e.g.: “13”.
    - DATE: Date timestamp, e.g.: “1779188276372”.
    - TIMESTAMP: Timestamp, e.g.: “1779188276372”.
    **Value Range**: Length is 1-512 characters.
  --job_config.sql_scripting_parameters.[N].value_type
    optional    string    body    **Parameter Description**: Placeholder type, used to identify the data type of the placeholder value.
    **Constraints**: N/A.
    **Value Range**: 
      - STRING: String type.
      - DECIMAL: Fixed-point number type.
      - INTEGER: Integer type.
      - DATE: Date type.
      - TIMESTAMP: Timestamp type.
    **Default Value**: STRING。
  --job_config.sql_scripting_result_to_obs
    optional    boolean    body    **Parameter Description**: Result write to OBS flag, used to control whether SQL script job execution results are written to OBS.
    **Constraints**: N/A.
    **Value Range**: 
    - true: Results written to OBS.
    - false: Results not written to OBS.
    **Default Value**: N/A.
  --job_config.type
    optional    string    body    **Parameter Description**: Job type.
    **Constraints**: Fixed value is spark_python_job。
    **Value Range**: N/A.
    **Default Value**: spark_python_job。
  --job_config.type
    optional    string    body    **Parameter Description**: Job type.
    **Constraints**: Fixed value is spark_sql_scripting_job。
    **Value Range**: N/A.
    **Default Value**: spark_sql_scripting_job。
  --job_config.type
    optional    string    body    **Parameter Description**: Job type.
    **Constraints**: Fixed value is spark_jar_job。
    **Value Range**: N/A.
    **Default Value**: spark_jar_job。
  --labels.[N].key
    optional    string    body    **Parameter Description**: Tag key, used to identify the unique key name of the tag.
    **Constraints**: N/A.
    **Value Range**: Length is 1-128 characters.
    **Default Value**: N/A.
  --labels.[N].value
    optional    string    body    **Parameter Description**: Tag value, used to identify the specific value of the tag.
    **Constraints**: N/A.
    **Value Range**: Length is 1-512 characters.
    **Default Value**: N/A.
  --logging_config.driver_loggers_level_of_class.[N].logger_level
    optional    string    body    **Parameter Description**: Log level configuration, used to control log output verbosity.
    **Constraints**: N/A.
    **Value Range**: 
    - DEBUG: Debug level.
    - TRACE: Trace level.
    - WARN: Warning level.
    - INFO: Information level.
    - ERROR: Error level.
    **Default Value**: INFO。
  --logging_config.driver_loggers_level_of_class.[N].logger_level
    optional    string    body    **Parameter Description**: Log level, used to control the log output verbosity of this class.
    **Constraints**: N/A.
  --logging_config.driver_loggers_level_of_class.[N].logger_name
    optional    string    body    **Parameter Description**: Log class name, used to specify the class name that needs log level configuration.
    **Constraints**: N/A.
    **Value Range**: Length is 1-256 characters.
    **Default Value**: N/A.
  --logging_config.driver_root_logger_level
    optional    string    body    **Parameter Description**: Log level configuration, used to control log output verbosity.
    **Constraints**: N/A.
    **Value Range**: 
    - DEBUG: Debug level.
    - TRACE: Trace level.
    - WARN: Warning level.
    - INFO: Information level.
    - ERROR: Error level.
    **Default Value**: INFO。
  --logging_config.driver_root_logger_level
    optional    string    body    **Parameter Description**: Driver root log level, used to control the overall log output level of the Driver.
    **Constraints**: N/A.
  --logging_config.executor_loggers_level_of_class.[N].logger_level
    optional    string    body    **Parameter Description**: Log level configuration, used to control log output verbosity.
    **Constraints**: N/A.
    **Value Range**: 
    - DEBUG: Debug level.
    - TRACE: Trace level.
    - WARN: Warning level.
    - INFO: Information level.
    - ERROR: Error level.
    **Default Value**: INFO。
  --logging_config.executor_loggers_level_of_class.[N].logger_level
    optional    string    body    **Parameter Description**: Log level, used to control the log output verbosity of this class.
    **Constraints**: N/A.
  --logging_config.executor_loggers_level_of_class.[N].logger_name
    optional    string    body    **Parameter Description**: Log class name, used to specify the class name that needs log level configuration.
    **Constraints**: N/A.
    **Value Range**: Length is 1-256 characters.
    **Default Value**: N/A.
  --logging_config.executor_root_logger_level
    optional    string    body    **Parameter Description**: Log level configuration, used to control log output verbosity.
    **Constraints**: N/A.
    **Value Range**: 
    - DEBUG: Debug level.
    - TRACE: Trace level.
    - WARN: Warning level.
    - INFO: Information level.
    - ERROR: Error level.
    **Default Value**: INFO。
  --logging_config.executor_root_logger_level
    optional    string    body    **Parameter Description**: Executor root log level, used to control the overall log output level of the Executor.
    **Constraints**: N/A.
  --resource_config.driver_resource_spec
    optional    string    body    **Parameter Description**: DriverResource specification, used to configure Driver CPU, memory, disk, etc.
    **Constraints**: N/A.
  --resource_config.driver_resource_spec.cpu
    optional    integer    body    **Parameter Description**: CPU core count, in millicores, used to specify CPU resources required for job execution.
    **Constraints**: N/A.
    **Value Range**: Minimum value is 1000, maximum value is 48000.
    **Default Value**: 1000。
  --resource_config.driver_resource_spec.disk
    optional    integer    body    **Parameter Description**: Local disk size, used to specify Spark job Driver and Executor local disk resources.
    **Constraints**: N/A.
    **Value Range**: Unit is GB, minimum value is 0, maximum value is 994.
    **Default Value**: N/A.
  --resource_config.driver_resource_spec.memory
    optional    integer    body    **Parameter Description**: Memory size, in MB, used to specify memory resources required for job execution.
    **Constraints**: N/A.
    **Value Range**: Minimum value is 1024, maximum value is 393216.
    **Default Value**: 4096。
  --resource_config.executor_number
    optional    integer    body    **Parameter Description**: Executor count, used to specify Spark job maximum Executor count. If this parameter is configured, dynamic resource allocation is enabled, with minimum Executor count of 1, initial Executor count of 1, and maximum Executor count as the configured value.
    **Constraints**: N/A.
    **Value Range**: 0~65535。
    **Default Value**: N/A.
  --resource_config.executor_resource_spec
    optional    string    body    **Parameter Description**: ExecutorResource specification, used to configure Executor CPU, memory, disk, etc.
    **Constraints**: N/A.
  --resource_config.executor_resource_spec.cpu
    optional    integer    body    **Parameter Description**: CPU core count, in millicores, used to specify CPU resources required for job execution.
    **Constraints**: N/A.
    **Value Range**: Minimum value is 1000, maximum value is 48000.
    **Default Value**: 1000。
  --resource_config.executor_resource_spec.disk
    optional    integer    body    **Parameter Description**: Local disk size, used to specify Spark job Driver and Executor local disk resources.
    **Constraints**: N/A.
    **Value Range**: Unit is GB, minimum value is 0, maximum value is 994.
    **Default Value**: N/A.
  --resource_config.executor_resource_spec.memory
    optional    integer    body    **Parameter Description**: Memory size, in MB, used to specify memory resources required for job execution.
    **Constraints**: N/A.
    **Value Range**: Minimum value is 1024, maximum value is 393216.
    **Default Value**: 4096。
  --restore_strategy.max_retry
    optional    integer    body    **Parameter Description**: Maximum retry count, used to control the automatic retry count after job failure. If the configured value is greater than 0, failure retry is automatically enabled; if not configured or configured as 0, job failure retry is not enabled.
    **Constraints**: N/A.
    **Value Range**: 0~65535。
    **Default Value**: 0。
  --restore_strategy.queued_timeout
    optional    integer    body    **Parameter Description**: Queue timeout, used to specify the maximum wait time after job submission, in minutes. If the job has not started running after this time, the job fails.
    **Constraints**: N/A.
    **Value Range**: 10~180。
    **Default Value**: 180。
  --restore_strategy.retry_delay
    optional    integer    body    **Parameter Description**: Retry interval, used to specify the time interval between each retry in the job failure retry mechanism, in seconds.
    **Constraints**: N/A.
    **Value Range**: 1~3600。
    **Default Value**: 30。
  --restore_strategy.running_timeout
    optional    integer    body    **Parameter Description**: Execution timeout, used to specify the maximum execution duration, in minutes. If the job has not finished after this time, the job will be cancelled and marked as execution timeout.
    **Constraints**: N/A.
    **Value Range**: 10~525600。
    **Default Value**: N/A.
  --spark_config.{*}
    optional    string    body    **Parameter Description**: User-defined Spark parameter configuration, used to optimize Spark job performance.
    **Constraints**: Supports up to 100 parameters.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud AIDataLake RunSparkJob --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud AIDataLake RunSparkJob --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "catalog_name": "string",
    "description": "string",
    "endpoint_name": "string",
    "image": {
      "image_id": "string",
      "image_version_id": "string"
    },
    "job_agency": "string",
    "job_config": {
      "dependency_archives": [
        {}
      ],
      "dependency_files": [
        {}
      ],
      "dependency_jars": [
        {}
      ],
      "dependency_py_files": [
        {}
      ],
      "main_args": [
        {}
      ],
      "main_class": "string",
      "main_jar": "string",
      "main_python_file": "string",
      "sql_scripting_file": "string",
      "sql_scripting_parameters": [
        {
          "key": "string",
          "value": "string",
          "value_type": "STRING"
        }
      ],
      "sql_scripting_result_to_obs": true,
      "type": "string"
    },
    "labels": [
      {
        "key": "string",
        "value": "string"
      }
    ],
    "logging_config": {
      "driver_loggers_level_of_class": [
        {
          "logger_level": {},
          "logger_name": "com.aaa.bbb.ccc"
        }
      ],
      "driver_root_logger_level": {},
      "executor_loggers_level_of_class": [
        {
          "logger_level": {},
          "logger_name": "com.aaa.bbb.ccc"
        }
      ],
      "executor_root_logger_level": {}
    },
    "name": "string",
    "resource_config": {
      "driver_resource_spec": {
        "cpu": 0,
        "disk": 0,
        "memory": 4096
      },
      "executor_number": 0,
      "executor_resource_spec": {
        "cpu": 0,
        "disk": 0,
        "memory": 4096
      }
    },
    "restore_strategy": {
      "max_retry": 0,
      "queued_timeout": 0,
      "retry_delay": 0,
      "running_timeout": 0
    },
    "spark_config": {
      "{*}": "value"
    }
  },
  "path": {
    "workspace_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud AIDataLake RunSparkJob --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  job_id
    string    **Parameter Description**: Spark Job ID, used to uniquely identify this Spark job.
    **Value Range**: Can only consist of hexadecimal characters, hyphens and underscores, length is 1-64 characters, e.g.: 1ee7d9db-90ec-4b71-89b8-0de936dade77.
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "job_id": "1ee7d9db-90ec-4b71-89b8-0de936dade77"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "AIDataLake.01011001",
  "error_msg": "Invalid parameter main_jar",
  "solution_msg": "Please check the input parameters according to the documentation(main_jar for jar job)."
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
