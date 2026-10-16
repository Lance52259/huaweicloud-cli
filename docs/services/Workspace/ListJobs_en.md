# ListJobs

Queries application installation jobs.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v1/{{project_id}}/app-center/jobs`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --app_id
    optional    string    query    Application ID.
  --instance_id
    optional    string    query    Instance ID.
  --job_status
    optional    string    query    Task status.
    **INIT**: being initialized
    **WAITING**: waiting for installation to complete
    **SUCCESS**: successful
    **FAIL**: failed
  --limit
    optional    integer    query    The number of records for each query ranges from 1 to 100. The default value is **10**.
  --offset
    optional    integer    query    Query offset. The default value is **0**.
  --target
    optional    string    query    User who installs the instance.
```

## Examples

1. Run `hcloud Workspace ListJobs --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace ListJobs --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "app_id": "value",
    "instance_id": "value",
    "job_status": "value",
    "limit": 1,
    "offset": 1,
    "target": "value"
  }
}
```

```bash
hcloud Workspace ListJobs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    Total number.
  items.[N].id
    string    Task ID.
  items.[N].app_id
    string    Application ID.
  items.[N].app_name
    string    Application name.
  items.[N].app_version
    string    Application version.
  items.[N].instance_id
    string    Instance ID (resource ID of a Workspace or Application Streaming instance).
  items.[N].instance_sid
    string    Instance SID.
  items.[N].instance_name
    string    Instance name.
  items.[N].operator
    string    Operator.
  items.[N].target
    string    Target user.
  items.[N].job_status
    string    Instance type:
    **INIT**: being initialized
    **WAITING**: waiting for installation to complete
    **SUCCESS**: successful
    **FAIL**: failed
  items.[N].error_message
    string    Task failure cause.
  items.[N].create_time
    string    Creation time.
  items.[N].update_time
    string    Update time.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 0,
  "items": [
    {
      "app_id": "xxxx-xxx-xxx-xxx",
      "app_name": "Workspace.exe",
      "app_version": "v1.1.1",
      "create_time": "2022-03-07T10:40:43.858Z",
      "error_message": "",
      "id": "xxxxx-xxx-xx",
      "instance_id": "xxx-xxxx-xxxx",
      "instance_name": "APS-XXXXXX",
      "instance_sid": "xxxx-xxx-xxxx",
      "job_status": "INIT",
      "operator": "zhangsan**@huawei.com",
      "target": "lisi**@huawei.com",
      "update_time": "2022-03-07T10:40:43.858Z"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
