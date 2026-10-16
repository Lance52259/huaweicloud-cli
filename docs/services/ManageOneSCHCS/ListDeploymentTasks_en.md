# ListDeploymentTasks

Query details about a historical execution record of a deployment task.

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /rest/application/v3.0/applications/{{application_id}}/deployments/{{deployment_id}}/historys/{{history_id}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --x-language
    optional    string    header    Indicates a language information.
  --application_id
    required    string    path    Indicates the application ID.
  --deployment_id
    required    string    path    Indicates the deployment task ID.
  --history_id
    required    string    path    Indicates the ID of historical deployment record.
  --server_id
    optional    string    query    Indicates the deployment server ID.
  --task_id
    optional    string    query    Indicates the ID of each step in the deployment details.
```

## Examples

1. Run `hcloud ManageOneSCHCS ListDeploymentTasks --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS ListDeploymentTasks --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "application_id": "value",
    "deployment_id": "value",
    "history_id": "value"
  },
  "query": {
    "server_id": "value",
    "task_id": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS ListDeploymentTasks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "tasks": [
    {
      "end_at": "2020-01-02 00:00:00",
      "history_id": "64f74bf0-486c-4bfb-9f4a-71992addfcf1",
      "out_put": "xxx",
      "out_put_param": "{}",
      "server_id": "90ac0a66-9407-4fd4-94e8-60fd7be8f371",
      "server_name": "ECS-001",
      "start_at": "2020-01-02 00:00:00",
      "status": "SUCCESS",
      "task_id": "64f74bf0-486c-4bfb-9f4a-71992addfcf1",
      "task_name": "Upload Software Package"
    }
  ],
  "total": 1
}
```

## Common Error Codes

No built-in error code data for this service.
