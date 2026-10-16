# ShowSparkJob

View the specified Spark job details, This API is synchronous. Includes complete information such as job ID, job name, job status, job configuration, resource configuration, image configuration, etc. Returns job details directly after successful call.

- Service: AIDataLake (AIDataLake)
- API Version: v2
- Request: `GET /v2/workspaces/{{workspace_id}}/spark-jobs/{{job_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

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
