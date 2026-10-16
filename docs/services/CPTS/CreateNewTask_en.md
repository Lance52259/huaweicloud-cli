# CreateNewTask

This API is used to create a task (v3).

- Service: CPTS (CPTS)
- API Version: v1
- Request: `POST /v3/{{project_id}}/tasks`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --case_id_list.[N]
    required    array<integer>    body    Associated case ID list.
  --name
    required    string    body    Task name.
  --operate_mode
    required    integer    body    Task pressure test mode. Options: **0**: duration; **1**: times; **2**: hybrid. This parameter is compatible with legacy fields in earlier versions, and the fixed value is 2.
  --parallel
    required    boolean    body    Whether to execute tasks concurrently.
  --project_id
    required    integer    body    Project ID.
  --enable_full_link
    optional    boolean    body    Whether full-link pressure test is supported.
```

## Examples

1. Run `hcloud CPTS CreateNewTask --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CPTS CreateNewTask --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "case_id_list": [
      {}
    ],
    "enable_full_link": true,
    "name": "value",
    "operate_mode": 1,
    "parallel": true,
    "project_id": 1
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud CPTS CreateNewTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  code
    string    Status code.
  message
    string    Response.
  task_id
    integer    Task ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "code": "SVCSTG.CPTS.0000000",
  "message": "success",
  "task_id": 294574
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
