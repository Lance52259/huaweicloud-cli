# BatchUpdateTaskStatus

This API is used to start or stop tasks.

- Service: CPTS (CPTS)
- API Version: v1
- Request: `POST /v1/{{project_id}}/test-suites/{{test_suit_id}}/tasks/batch-update-task-status`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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

1. Run `hcloud CPTS BatchUpdateTaskStatus --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CPTS BatchUpdateTaskStatus --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "cluster_id": 1,
    "cluster_type": "value",
    "enterprise_project_id": "value",
    "network_info": {
      "network_type": "value"
    },
    "project_id": 1,
    "status": 1,
    "task_id_list": [
      {}
    ],
    "type": 1,
    "without_package": 1
  },
  "path": {
    "project_id": "value",
    "test_suit_id": 1
  }
}
```

```bash
hcloud CPTS BatchUpdateTaskStatus --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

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
