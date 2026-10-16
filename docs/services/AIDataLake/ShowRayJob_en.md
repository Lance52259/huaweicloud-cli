# ShowRayJob

Show Ray Job Details. This API is synchronous. After show Ray Job Details request is sent successfully, the result is returned.

- Service: AIDataLake (AIDataLake)
- API Version: v2
- Request: `GET /v2/workspaces/{{workspace_id}}/ray-jobs/{{job_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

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
