# RunRayJob

Run Ray Job. This API is asynchronous. After run Ray Job request returns job_ID, at this point the run Ray Job is not immediately complete, need to call[Show Ray Job Details](ShowRayJob.xml) to query job status, when job status is SUCCEEDED, the run Ray Job succeeded.

- Service: AIDataLake (AIDataLake)
- API Version: v2
- Request: `POST /v2/workspaces/{{workspace_id}}/ray-jobs`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Client-Token
    optional    string    header    **Parameter Description**: Idempotency check unique identifier, not required. Requests with the same token within 1 hour will be treated as duplicate requests, returning the previous successful response.
    **Constraints**: length0-128。
    **Value Range**: N/A.
    **Default Value**: N/A.
  --workspace_id
    required    string    path    **Parameter Description**: Workspace ID.
    **Constraints**: N/A.
    **Value Range**: Length is 1-36 characters, supports uppercase and lowercase English letters, numbers, and hyphens.
    **Default Value**: N/A.
  --config
    required    string    body    **Parameter Description**: RayJob type configuration information. key is the config item name, value is the config item value.
    **Constraints**: N/A.
  --config.entrypoint
    required    string    body    **Parameter Description**: Run Ray Job main script.
    **Constraints**: N/A.
    **Value Range**: Length is1~102400characters.
    **Default Value**: N/A.
  --endpoint_name
    required    string    body    **Parameter Description**: Endpoint name.
    **Constraints**: N/A.
    **Value Range**: Length is 1-63 characters. Combination of lowercase letters, numbers, hyphens. Starts with a letter, ends with a letter or number.
    **Default Value**: N/A.
  --name
    required    string    body    **Parameter Description**: JobName.
    **Constraints**: N/A.
    **Value Range**: Length is 1-47 characters, combination of English letters, numbers and hyphens.
    **Default Value**: N/A.
  --name
    required    string    body    **Parameter Description**: JobName.
    **Constraints**: N/A.
    **Value Range**: Length is 1-47 English letters, numbers, hyphens.
    **Default Value**: N/A.
  --config.image.image_id
    optional    string    body    **Parameter Description**: Image ID. For how to obtain, see[View image list](ListV2TenantImages.xml)。
    **Constraints**: N/A.
    **Value Range**: Length is 32-36 characters, combination of English letters, numbers and hyphens.
    **Default Value**: N/A.
  --config.image.image_version_id
    optional    string    body    **Parameter Description**: Image version ID. For how to obtain, see[Show Image](ShowV2TenantImage.xml)。
    **Constraints**: N/A.
    **Value Range**: Length is 32-36 characters, combination of English letters, numbers and hyphens.
    **Default Value**: N/A.
  --config.job_config
    optional    string    body    -
  --config.job_config.raycluster_endpoint_name.[N]
    optional    array<string>    body    **Parameter Description**: Ray cluster endpoint where the job will run list, can set multiple.
    **Constraints**: N/A.
    **Value Range**: Each element minimum length 1, maximum length 63.
    **Default Value**: N/A.
  --config.job_config.task_resources.[N]
    optional    array<string>    body    **Parameter Description**: Resource type can include: NPU, CPU, GPU, MEM.
    **Constraints**: N/A.
    **Value Range**: Minimum length 3, maximum length 3.
    **Default Value**: N/A.
  --config.metadata.{*}
    optional    string    body    **Parameter Description**: User-defined job metadata (key-value pairs).
    **Constraints**: Number of key-value pairs is 0-255. key and value cannot be empty, length does not exceed 255 characters 。
  --config.rayjob_strategy.max_retry
    optional    integer    body    **Parameter Description**: Maximum retry count, used to control the automatic retry count after job failure. If the configured value is greater than 0, failure retry is automatically enabled; if not configured or configured as 0, job failure retry is not enabled.
    **Constraints**: N/A.
    **Value Range**: 0~65535。
    **Default Value**: 0。
  --config.rayjob_strategy.queued_timeout
    optional    integer    body    Job submission timeout. If the job has not started running after this time, the job fails. Default job submission timeout is 3 hours, maximum is 1 day, minimum value is 10 minutes. Unit: minutes. Value range is 10-1440, in minutes.
  --config.rayjob_strategy.retry_delay
    optional    integer    body    **Parameter Description**: Retry interval, used to specify the time interval between each retry in the job failure retry mechanism, in seconds.
    **Constraints**: N/A.
    **Value Range**: 1~3600。
    **Default Value**: 30。
  --config.rayjob_strategy.running_timeout
    optional    integer    body    Job execution timeout. If the job has not finished after this time, the job will be cancelled and marked as failed. Default value is -1, meaning no execution timeout is configured. Minimum is 10 minutes, maximum is 7 days. Unit: minutes. Value range is -1 to 10080 (-1 means no timeout), in minutes.
  --config.resource_config.head_resource_spec
    optional    string    body    **Parameter Description**: headResource configuration.
    **Constraints**: Only configured when submitting jobs to RayJob endpoints.
  --config.resource_config.head_resource_spec.cpu
    optional    integer    body    **Parameter Description**: CPU core count, in millicores.
    **Constraints**: N/A.
    **Value Range**: Minimum value is 1000.
    **Default Value**: N/A.
  --config.resource_config.head_resource_spec.gpu
    optional    number    body    **Parameter Description**: GPU count of the node.
    **Constraints**: Does not support values less than 1 or values with decimal parts (e.g. 0.5, 1.5）。
    **Value Range**: Must be configured as greater than or equal to 1.0, and must be an integer value (e.g. 1.0, 2.0, 3.0, ...）。
    **Default Value**: N/A.
  --config.resource_config.head_resource_spec.memory
    optional    integer    body    **Parameter Description**: Single head memory size, in MB.
    **Constraints**: N/A.
    **Value Range**: Minimum value is 1024.
    **Default Value**: N/A.
  --config.resource_config.head_resource_spec.npu
    optional    number    body    **Parameter Description**: NPU count of the node.
    **Constraints**: Does not support values less than 1 or values with decimal parts (e.g. 0.5, 1.5）。
    **Value Range**: Must be configured as greater than or equal to 1.0, and must be an integer value (e.g. 1.0, 2.0, 3.0, ...）。
    **Default Value**: N/A.
  --config.resource_config.worker_resource_spec.[N].cpu
    optional    integer    body    **Parameter Description**: CPU core count, in millicores.
    **Constraints**: N/A.
    **Value Range**: Minimum value is 1000.
    **Default Value**: N/A.
  --config.resource_config.worker_resource_spec.[N].enable_autoscaling
    optional    boolean    body    **Parameter Description**: Whether to enable worker node elastic scaling.
    **Constraints**: N/A.
    **Value Range**: Optional values:
      - true: Enable elastic scaling. When this value is set, worker_min_replicas and worker_max_replicas must be set.
      - false: Do not enable elastic scaling. When this value is set, worker_replicas must be set.
    **Default Value**: false。
  --config.resource_config.worker_resource_spec.[N].gpu
    optional    number    body    **Parameter Description**: GPU count of the node.
    **Constraints**: Does not support values less than 1 or values with decimal parts (e.g. 0.5, 1.5）。
    **Value Range**: Must be configured as greater than or equal to 1.0, and must be an integer value (e.g. 1.0, 2.0, 3.0, ...）。
    **Default Value**: N/A.
  --config.resource_config.worker_resource_spec.[N].memory
    optional    integer    body    **Parameter Description**: Memory size, in MB.
    **Constraints**: N/A.
    **Value Range**: Minimum value is 1024.
    **Default Value**: N/A.
  --config.resource_config.worker_resource_spec.[N].npu
    optional    number    body    **Parameter Description**: NPU count of the node.
    **Constraints**: Does not support values less than 1 or values with decimal parts (e.g. 0.5, 1.5）。
    **Value Range**: Must be configured as greater than or equal to 1.0, and must be an integer value (e.g. 1.0, 2.0, 3.0, ...）。
    **Default Value**: N/A.
  --config.resource_config.worker_resource_spec.[N].worker_max_replicas
    optional    integer    body    **Parameter Description**: Worker maximum replica count.
    **Constraints**: N/A.
    **Value Range**: 1~64。
    **Default Value**: N/A.
  --config.resource_config.worker_resource_spec.[N].worker_min_replicas
    optional    integer    body    **Parameter Description**: Worker minimum replica count.
    **Constraints**: N/A.
    **Value Range**: 0~64。
    **Default Value**: N/A.
  --config.resource_config.worker_resource_spec.[N].worker_replicas
    optional    integer    body    **Parameter Description**: Worker replica count.
    **Constraints**: N/A.
    **Value Range**: 1~64。
    **Default Value**: N/A.
  --config.runtime_env.config.{*}
    optional    object    body    **Parameter Description**: Runtime environment configuration. key is the config item name, value is the config item value.
    **Constraints**: N/A.
  --config.runtime_env.env_vars.{*}
    optional    string    body    **Parameter Description**: Environment variables to set. key is the variable name, value is the variable value, both String type.
    **Constraints**: N/A.
  --config.runtime_env.pip.[N]
    optional    array<string>    body    **Parameter Description**: pip package item.
    **Constraints**: N/A.
    **Value Range**: Minimum length 1, maximum length 127.
    **Default Value**: N/A.
  --config.runtime_env.working_dir
    optional    string    body    **Parameter Description**: Working directory where the code will run.
    **Constraints**: Must be a remote URI, such as OBS path.
    **Value Range**: Minimum length 1, maximum length 2048.
    **Default Value**: N/A.
  --description
    optional    string    body    **Parameter Description**: Description information.
    **Constraints**: N/A.
    **Value Range**: Length is 0-1024 characters, combination of Chinese characters, English letters, numbers, underscores, hyphens, dots, and spaces.
    **Default Value**: N/A.
  --description
    optional    string    body    **Parameter Description**: Description information.
    **Constraints**: N/A.
    **Value Range**: 0~1024。
    **Default Value**: N/A.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud AIDataLake RunRayJob --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud AIDataLake RunRayJob --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "config": {
      "entrypoint": "string",
      "image": {
        "image_id": "string",
        "image_version_id": "string"
      },
      "job_config": {
        "raycluster_endpoint_name": [
          {}
        ],
        "task_resources": [
          {}
        ]
      },
      "metadata": {
        "{*}": "value"
      },
      "rayjob_strategy": {
        "max_retry": 0,
        "queued_timeout": 0,
        "retry_delay": 0,
        "running_timeout": 0
      },
      "resource_config": {
        "head_resource_spec": {
          "cpu": 0,
          "gpu": 0,
          "memory": 0,
          "npu": 0
        },
        "worker_resource_spec": [
          {
            "cpu": 0,
            "enable_autoscaling": true,
            "gpu": 0,
            "memory": 0,
            "npu": 0,
            "worker_max_replicas": 0,
            "worker_min_replicas": 0,
            "worker_replicas": 0
          }
        ]
      },
      "runtime_env": {
        "config": {
          "{*}": "value"
        },
        "env_vars": {
          "{*}": "value"
        },
        "pip": [
          {}
        ],
        "working_dir": "string"
      }
    },
    "description": {},
    "endpoint_name": "string",
    "name": {}
  },
  "path": {
    "workspace_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud AIDataLake RunRayJob --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 202) fields:

```text
  job_id
    string    **Parameter Description**: Job ID.
    **Value Range**: Length is 1-36 characters, combination of English letters, numbers and hyphens.
```

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "job_id": "ac8111bf-3601-4905-8ddd-b41d3e636a4e"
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
  "error_code": "AIDataLake.01042001",
  "error_msg": "Endpoint not exists in workspace.",
  "solution_msg": "Please check if endpoint or workspace is correct."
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
