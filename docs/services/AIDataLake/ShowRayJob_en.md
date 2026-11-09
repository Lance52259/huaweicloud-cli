# ShowRayJob

Show Ray Job Details. This API is synchronous. After show Ray Job Details request is sent successfully, the result is returned.

- Service: AIDataLake (AIDataLake)
- API Version: v2
- Request: `GET /v2/workspaces/{{workspace_id}}/ray-jobs/{{job_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --job_id
    required    string    path    **Parameter Description**: Job ID.
    **Constraints**: N/A.
    **Value Range**: Length is 1-36 characters, combination of letters, numbers and hyphens.
    **Default Value**: N/A.
  --workspace_id
    required    string    path    **Parameter Description**: Workspace ID.
    **Constraints**: N/A.
    **Value Range**: Length is 1-36 characters, supports uppercase and lowercase English letters, numbers, and hyphens.
    **Default Value**: N/A.
```

## Examples

```bash
hcloud AIDataLake ShowRayJob --cli-profile=profileName --job_id=value --workspace_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  name
    string    **Parameter Description**: JobName.
    **Constraints**: N/A.
    **Value Range**: Length is 1-47 English letters, numbers, hyphens.
    **Default Value**: N/A.
  name
    string    **Parameter Description**: JobName.
    **Constraints**: N/A.
    **Value Range**: Length is 1-47 characters, combination of English letters, numbers and hyphens.
    **Default Value**: N/A.
  endpoint_name
    string    **Parameter Description**: Endpoint name.
    **Constraints**: N/A.
    **Value Range**: Length is 1-63 characters. Combination of lowercase letters, numbers, hyphens. Starts with a letter, ends with a letter or number.
    **Default Value**: N/A.
  config
    string    **Parameter Description**: RayJob type configuration information. key is the config item name, value is the config item value.
    **Constraints**: N/A.
  config.entrypoint
    string    **Parameter Description**: Run Ray Job main script.
    **Constraints**: N/A.
    **Value Range**: Length is1~102400characters.
    **Default Value**: N/A.
  config.job_config
    string    -
  config.job_config.raycluster_endpoint_name.[N]
    array<string>    **Parameter Description**: Ray cluster endpoint where the job will run list, can set multiple.
    **Constraints**: N/A.
    **Value Range**: Each element minimum length 1, maximum length 63.
    **Default Value**: N/A.
  config.job_config.task_resources.[N]
    array<string>    **Parameter Description**: Resource type can include: NPU, CPU, GPU, MEM.
    **Constraints**: N/A.
    **Value Range**: Minimum length 3, maximum length 3.
    **Default Value**: N/A.
  config.runtime_env.working_dir
    string    **Parameter Description**: Working directory where the code will run.
    **Constraints**: Must be a remote URI, such as OBS path.
    **Value Range**: Minimum length 1, maximum length 2048.
    **Default Value**: N/A.
  config.runtime_env.pip.[N]
    array<string>    **Parameter Description**: pip package item.
    **Constraints**: N/A.
    **Value Range**: Minimum length 1, maximum length 127.
    **Default Value**: N/A.
  config.runtime_env.env_vars.{*}
    string    **Parameter Description**: Environment variables to set. key is the variable name, value is the variable value, both String type.
    **Constraints**: N/A.
  config.runtime_env.config.{*}
    object    **Parameter Description**: Runtime environment configuration. key is the config item name, value is the config item value.
    **Constraints**: N/A.
  config.image.image_id
    string    **Parameter Description**: Image ID. For how to obtain, see[View image list](ListV2TenantImages.xml)。
    **Constraints**: N/A.
    **Value Range**: Length is 32-36 characters, combination of English letters, numbers and hyphens.
    **Default Value**: N/A.
  config.image.image_version_id
    string    **Parameter Description**: Image version ID. For how to obtain, see[Show Image](ShowV2TenantImage.xml)。
    **Constraints**: N/A.
    **Value Range**: Length is 32-36 characters, combination of English letters, numbers and hyphens.
    **Default Value**: N/A.
  config.resource_config.head_resource_spec
    string    **Parameter Description**: headResource configuration.
    **Constraints**: Only configured when submitting jobs to RayJob endpoints.
  config.resource_config.head_resource_spec.cpu
    integer    **Parameter Description**: CPU core count, in millicores.
    **Constraints**: N/A.
    **Value Range**: Minimum value is 1000.
    **Default Value**: N/A.
  config.resource_config.head_resource_spec.memory
    integer    **Parameter Description**: Single head memory size, in MB.
    **Constraints**: N/A.
    **Value Range**: Minimum value is 1024.
    **Default Value**: N/A.
  config.resource_config.head_resource_spec.gpu
    number    **Parameter Description**: GPU count of the node.
    **Constraints**: Does not support values less than 1 or values with decimal parts (e.g. 0.5, 1.5）。
    **Value Range**: Must be configured as greater than or equal to 1.0, and must be an integer value (e.g. 1.0, 2.0, 3.0, ...）。
    **Default Value**: N/A.
  config.resource_config.head_resource_spec.npu
    number    **Parameter Description**: NPU count of the node.
    **Constraints**: Does not support values less than 1 or values with decimal parts (e.g. 0.5, 1.5）。
    **Value Range**: Must be configured as greater than or equal to 1.0, and must be an integer value (e.g. 1.0, 2.0, 3.0, ...）。
    **Default Value**: N/A.
  config.resource_config.worker_resource_spec.[N].cpu
    integer    **Parameter Description**: CPU core count, in millicores.
    **Constraints**: N/A.
    **Value Range**: Minimum value is 1000.
    **Default Value**: N/A.
  config.resource_config.worker_resource_spec.[N].memory
    integer    **Parameter Description**: Memory size, in MB.
    **Constraints**: N/A.
    **Value Range**: Minimum value is 1024.
    **Default Value**: N/A.
  config.resource_config.worker_resource_spec.[N].gpu
    number    **Parameter Description**: GPU count of the node.
    **Constraints**: Does not support values less than 1 or values with decimal parts (e.g. 0.5, 1.5）。
    **Value Range**: Must be configured as greater than or equal to 1.0, and must be an integer value (e.g. 1.0, 2.0, 3.0, ...）。
    **Default Value**: N/A.
  config.resource_config.worker_resource_spec.[N].npu
    number    **Parameter Description**: NPU count of the node.
    **Constraints**: Does not support values less than 1 or values with decimal parts (e.g. 0.5, 1.5）。
    **Value Range**: Must be configured as greater than or equal to 1.0, and must be an integer value (e.g. 1.0, 2.0, 3.0, ...）。
    **Default Value**: N/A.
  config.resource_config.worker_resource_spec.[N].worker_replicas
    integer    **Parameter Description**: Worker replica count.
    **Constraints**: N/A.
    **Value Range**: 1~64。
    **Default Value**: N/A.
  config.resource_config.worker_resource_spec.[N].enable_autoscaling
    boolean    **Parameter Description**: Whether to enable worker node elastic scaling.
    **Constraints**: N/A.
    **Value Range**: Optional values:
      - true: Enable elastic scaling. When this value is set, worker_min_replicas and worker_max_replicas must be set.
      - false: Do not enable elastic scaling. When this value is set, worker_replicas must be set.
    **Default Value**: false。
  config.resource_config.worker_resource_spec.[N].worker_min_replicas
    integer    **Parameter Description**: Worker minimum replica count.
    **Constraints**: N/A.
    **Value Range**: 0~64。
    **Default Value**: N/A.
  config.resource_config.worker_resource_spec.[N].worker_max_replicas
    integer    **Parameter Description**: Worker maximum replica count.
    **Constraints**: N/A.
    **Value Range**: 1~64。
    **Default Value**: N/A.
  config.rayjob_strategy.queued_timeout
    integer    Job submission timeout. If the job has not started running after this time, the job fails. Default job submission timeout is 3 hours, maximum is 1 day, minimum value is 10 minutes. Unit: minutes. Value range is 10-1440, in minutes.
  config.rayjob_strategy.running_timeout
    integer    Job execution timeout. If the job has not finished after this time, the job will be cancelled and marked as failed. Default value is -1, meaning no execution timeout is configured. Minimum is 10 minutes, maximum is 7 days. Unit: minutes. Value range is -1 to 10080 (-1 means no timeout), in minutes.
  config.rayjob_strategy.max_retry
    integer    **Parameter Description**: Maximum retry count, used to control the automatic retry count after job failure. If the configured value is greater than 0, failure retry is automatically enabled; if not configured or configured as 0, job failure retry is not enabled.
    **Constraints**: N/A.
    **Value Range**: 0~65535。
    **Default Value**: 0。
  config.rayjob_strategy.retry_delay
    integer    **Parameter Description**: Retry interval, used to specify the time interval between each retry in the job failure retry mechanism, in seconds.
    **Constraints**: N/A.
    **Value Range**: 1~3600。
    **Default Value**: 30。
  config.metadata.{*}
    string    **Parameter Description**: User-defined job metadata (key-value pairs).
    **Constraints**: Number of key-value pairs is 0-255. key and value cannot be empty, length does not exceed 255 characters 。
  description
    string    **Parameter Description**: Description information.
    **Constraints**: N/A.
    **Value Range**: Length is 0-1024 characters, combination of Chinese characters, English letters, numbers, underscores, hyphens, dots, and spaces.
    **Default Value**: N/A.
  description
    string    **Parameter Description**: Description information.
    **Constraints**: N/A.
    **Value Range**: 0~1024。
    **Default Value**: N/A.
  id
    string    **Parameter Description**: Job ID.
    **Value Range**: Length is 1-36 characters, combination of English letters, numbers and hyphens.
  duration
    integer    **Parameter Description**: Running duration, unit: seconds.
    **Constraints**: N/A.
    **Value Range**: N/A.
    **Default Value**: N/A.
  submission_id
    string    **Parameter Description**: Ray Unique ID identifier for the job.
    **Constraints**: N/A.
    **Value Range**: Length is0~64characters.
    **Default Value**: N/A.
  endpoint_type
    string    **Parameter Description**: Endpoint type corresponding to the job.
    **Constraints**: N/A.
    **Value Range**: 
      - RAY_JOB: RayJob type endpoint job;
      - RAY_CLUSTER: RayCluster type endpoint job;
      - RAY_FEDERATION: Ray federation endpoint job.
    **Default Value**: N/A.
  endpoint_id
    string    **Parameter Description**: Endpoint ID.
    **Value Range**: Length is 1-64 characters, supports uppercase and lowercase English letters, numbers, and hyphens.
  federation_id
    string    **Parameter Description**: Federation ID.
    **Constraints**: If the job is not submitted to a federation endpoint, this field is an empty string.
    **Value Range**: Length is 32-36 characters, combination of English letters, numbers and hyphens.
    **Default Value**: N/A.
  federation_name
    string    **Parameter Description**: Federation name.
    **Constraints**: N/A.
    **Value Range**: Length is 1-63 characters.
    **Default Value**: N/A.
  create_time
    string    **Parameter Description**: Creation time. Uses UTC time format, format is yyyy-MM-ddTHH:mm:ssZ, e.g. 2023-05-30T12:24:30.401Z。
    **Constraints**: N/A.
    **Value Range**: N/A.
    **Default Value**: N/A.
  update_time
    string    **Parameter Description**: Update time. Uses UTC time format, format is yyyy-MM-ddTHH:mm:ssZ, e.g. 2023-05-30T12:24:30.401Z。
    **Constraints**: N/A.
    **Value Range**: N/A.
    **Default Value**: N/A.
  start_time
    string    **Parameter Description**: Job start execution time. Uses UTC time format, format is yyyy-MM-ddTHH:mm:ssZ, e.g. 2023-05-30T12:24:30.401Z。
    **Constraints**: N/A.
    **Value Range**: N/A.
    **Default Value**: N/A.
  end_time
    string    **Parameter Description**: End time. Uses UTC time format, format is yyyy-MM-ddTHH:mm:ssZ, e.g. 2023-05-30T12:24:30.401Z。
    **Constraints**: N/A.
    **Value Range**: N/A.
    **Default Value**: N/A.
  status
    string    **Parameter Description**: Running status.
    **Constraints**: N/A.
    **Value Range**: 
      - QUEUED：Queued.
      - PENDING: Pending.
      - RUNNING: Running.
      - CANCELING: Cancelling.
      - CANCELED: Cancelled.
      - FAILED: Failed.
      - QUEUED_TIMEOUT: Queue timeout.
      - RUNNING_TIMEOUT: Execution timeout.
      - SUCCEEDED: Success
    **Default Value**: N/A.
  create_user.domain_name
    string    **Parameter Description**: Account name.
    **Constraints**: N/A.
    **Value Range**: Length is[0,64]characters.
    **Default Value**: N/A.
  create_user.domain_id
    string    **Parameter Description**: Account ID.
    **Constraints**: N/A.
    **Value Range**: Length is[1,36]of numbers, English letters and hyphens (-).
    **Default Value**: N/A.
  create_user.user_name
    string    **Parameter Description**: User name.
    **Constraints**: N/A.
    **Value Range**: Length is[0,64]characters.
    **Default Value**: N/A.
  create_user.user_id
    string    **Parameter Description**: User ID.
    **Constraints**: N/A.
    **Value Range**: Length is[1,36]of numbers, English letters and hyphens (-).
    **Default Value**: N/A.
  error.error_code
    string    **Parameter Description**: Error code.
    **Value Range**: Length is 8-36 characters.
  error.error_msg
    string    **Parameter Description**: Error description.
    **Value Range**: Length is 2-4096 characters.
  error.solution_msg
    string    **Parameter Description**: Solution description.
    **Value Range**: Length is 2-4096 characters.
  history_server_enabled
    boolean    **Parameter Description**: Indicates whether the job has enabled the history server (History Server) function.
    **Constraints**: N/A.
    **Value Range**: 
      - true: Enable History Server。
      - false: Disable History Server。
    **Default Value**: false。
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "config": {
    "entrypoint": "echo helloworldstart;\\n sleep 100;\\necho helloworldend;\\n",
    "image": {
      "image_id": "2ca95307-9e39-4ab5-a101-7c05486977b4",
      "image_version_id": "8952ce4a-86bb-4f24-95e8-f2091bfa3f49"
    },
    "rayjob_strategy": {
      "queued_timeout": 180,
      "running_timeout": 180
    },
    "resource_config": {
      "head_resource_spec": {
        "cpu": 2000,
        "gpu": 1,
        "memory": 4096,
        "npu": 1
      },
      "worker_resource_spec": [
        {
          "cpu": 2000,
          "enable_autoscaling": true,
          "gpu": 1,
          "memory": 4096,
          "npu": 1,
          "worker_max_replicas": 1,
          "worker_min_replicas": 1,
          "worker_replicas": 1
        }
      ]
    }
  },
  "create_time": "2026-06-27T10:05:24.593+00:00",
  "create_user": {
    "domain_id": "your-domain-id",
    "domain_name": "your_domain_name",
    "user_id": "your-user-id",
    "user_name": "your_user_name"
  },
  "description": "rayjob1",
  "duration": 325,
  "end_time": "2026-06-27T10:10:57.000+00:00",
  "endpoint_name": "ray-cpu-endpoint",
  "error": {
    "error_code": "AIDataLake.00000000",
    "error_msg": "Job finished successfully.",
    "solution_msg": ""
  },
  "federation_name": "ray-abc-federation",
  "history_server_enabled": false,
  "id": "019ef7e8-a783-78aa-bd98-6f56b32786c4",
  "name": "rayjob1",
  "start_time": "2026-06-27T10:05:32.000+00:00",
  "status": "SUCCEEDED",
  "update_time": "2026-06-27T10:10:57.177+00:00"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "AIDataLake.01011001",
  "error_msg": "Invalid parameter name",
  "solution_msg": "Please check the input parameters according to the documentation(name for ray job)."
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
### Error response example (HTTP 404)

```json
{
  "error_code": "AIDataLake.01051001",
  "error_msg": "Ray job does not exist",
  "solution_msg": "Please check if ray job is entered correctly."
}
```
### Error response example (HTTP 408)

```json
{
  "error_code": "common.00000408",
  "error_msg": "timeout exception occurred",
  "solution_msg": "The backend request timed out, check service health and network connectivity, then retry."
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "common.00000500",
  "error_msg": "internal error",
  "solution_msg": "Contact operations for analysis."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
