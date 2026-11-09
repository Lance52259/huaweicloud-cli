# BatchUpdateTaskStatus

This API is used to start or stop tasks.

- Service: CPTS (CPTS)
- API Version: v1
- Request: `POST /v1/{{project_id}}/test-suites/{{test_suit_id}}/tasks/batch-update-task-status`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --test_suit_id
    required    integer    path    Project ID.
  --cluster_id
    required    integer    body    cluster_id
  --cluster_type
    required    string    body    cluster_type
  --project_id
    required    integer    body    Project ID.
  --status
    required    integer    body    status
  --task_id_list.[N]
    required    array<integer>    body    Task ID list.
  --enterprise_project_id
    optional    string    body    Enterprise project ID.
  --network_info.network_type
    optional    string    body    network_type
  --type
    optional    integer    body    Type (**0**: old version task; **1**: new version task).
  --without_package
    optional    integer    body    without_package
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CPTS BatchUpdateTaskStatus --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CPTS BatchUpdateTaskStatus --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "cluster_id": 0,
    "cluster_type": "shared-cluster-internet",
    "enterprise_project_id": "value",
    "network_info": {
      "network_type": "internet"
    },
    "project_id": 1,
    "status": 9,
    "task_id_list": [
      {}
    ],
    "type": 1,
    "without_package": 0
  },
  "path": {
    "project_id": "value",
    "test_suit_id": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CPTS BatchUpdateTaskStatus --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  code
    string    Status code.
  extend
    object    Extended field.
  message
    string    Response.
  result
    array    Response object for starting or stopping tasks.
  result.task_id
    integer    Task ID.
  result.task_run_id
    integer    Report ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "code": "SVCSTG.CPTS.0000000",
  "extend": null,
  "message": "success",
  "result": [
    {
      "task_id": 22709,
      "task_run_id": 43169
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
