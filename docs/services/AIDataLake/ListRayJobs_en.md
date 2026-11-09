# ListRayJobs

List all Ray jobs. List jobs under the workspace with pagination. This API is synchronous. After the request is sent, the result is returned.

- Service: AIDataLake (AIDataLake)
- API Version: v2
- Request: `GET /v2/workspaces/{{workspace_id}}/ray-jobs`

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
    optional    integer    query    **Parameter Description**: Used for querying creation Jobs after this time point. Unix timestamp, unit: milliseconds.
    **Constraints**: N/A.
    **Value Range**: N/A.
    **Default Value**: N/A.
  --create_time_before
    optional    integer    query    **Parameter Description**: Used for querying creation Jobs before this time point. Unix timestamp, unit: milliseconds.
    **Constraints**: N/A.
    **Value Range**: N/A.
    **Default Value**: N/A.
  --endpoint_name
    optional    string    query    **Parameter Description**: By endpoint name search parameter.
    **Constraints**: N/A.
    **Value Range**: Length is 1-64 characters, combination of Chinese characters, English letters, numbers, underscores, hyphens, dots, and spaces.
    **Default Value**: N/A.
  --federation_name
    optional    string    query    **Parameter Description**: This parameter is used to search endpoints by federation name.
    **Constraints**: N/A.
    **Value Range**: Length is 1-64 characters, combination of Chinese characters, English letters, numbers, underscores, hyphens, dots, and spaces.
    **Default Value**: N/A.
  --id
    optional    string    query    **Parameter Description**: By job ID search.
    **Constraints**: N/A.
    **Value Range**: Length is 1-36 characters, combination of English letters, numbers and hyphens.
    **Default Value**: N/A.
  --limit
    optional    integer    query    **Parameter Description**: Specifies the maximum number of items returned per page.
    **Constraints**: N/A.
    **Value Range**: 1~100。
    **Default Value**: 10。
  --marker
    optional    string    query    **Parameter Description**: Last record ID in the previous page, pass empty value when querying the first page.
    **Constraints**: N/A.
    **Value Range**: Length is 1-36 characters, supports uppercase and lowercase English letters, numbers, and hyphens.
    **Default Value**: N/A.
  --name
    optional    string    query    **Parameter Description**: Search jobs by name.
    **Constraints**: N/A.
    **Value Range**: Length is 1-64 characters, combination of Chinese characters, letters, numbers, underscores and hyphens.
    **Default Value**: N/A.
  --status
    optional    array    query    **Parameter Description**: Status filter, supports multiple status queries, default queries all.
    **Constraints**: N/A.
    **Value Range**: Optional values:
      - QUEUED：Queued.
      - PENDING: Pending.
      - RUNNING: Running.
      - CANCELING: Cancelling.
      - CANCELED: Cancelled.
      - FAILED: Failed.
      - QUEUED_TIMEOUT: Queue timeout.
      - RUNNING_TIMEOUT: Execution timeout.
      - SUCCEEDED: Success。
    **Default Value**: N/A.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud AIDataLake ListRayJobs --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud AIDataLake ListRayJobs --skeleton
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
    "endpoint_name": "value",
    "federation_name": "value",
    "id": "value",
    "limit": 1,
    "marker": "value",
    "name": "value",
    "status": [
      "value1"
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud AIDataLake ListRayJobs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  next_marker
    string    **Parameter Description**: Marker value for the next page query. If empty, indicates the current page is the last page.
    **Constraints**: N/A.
    **Value Range**: N/A.
    **Default Value**: N/A.
  previous_marker
    string    **Parameter Description**: Returns the previous page query address, empty means it is the first page.
    **Constraints**: N/A.
    **Value Range**: N/A.
    **Default Value**: N/A.
  current_count
    integer    **Parameter Description**: Total records for this query.
    **Constraints**: N/A.
    **Value Range**: N/A.
    **Default Value**: N/A.
  jobs.[N]
    array<string>    **Parameter Description**: Job detail information.
    **Constraints**: N/A.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "current_count": 1,
  "jobs": [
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
  ],
  "next_marker": "",
  "previous_marker": ""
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
  "error_code": "AIDataLake.00090009",
  "error_msg": "The resource not exists.",
  "solution_msg": "Please try to use correct info."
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
