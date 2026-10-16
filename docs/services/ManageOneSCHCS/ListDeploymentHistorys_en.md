# ListDeploymentHistorys

Query historical execution records of a deployment task.

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /rest/application/v3.0/applications/{{application_id}}/deployments/{{deployment_id}}/historys`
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
    required    string    path    Indicates the deployment ID.
  --execute_user_id
    optional    string    query    Indicates the executor ID of a deployment task.
  --id
    optional    string    query    Indicates the ID of historical deployment record.
  --limit
    optional    string    query    Maximum number of items displayed on each page.The value ranges from 1 to 50.
  --name
    optional    string    query    Indicates the name of historical deployment record, supporting fuzzy query.
  --start
    optional    string    query    Indicates the start position for pagination query. The default value is 0.
  --status
    optional    string    query    Indicates a historical execution result of a deployment task. The value can be FINISHED, INIT (to be deployed), DEPLOYING, ABNORMAL, STOPPED, or STOPPING.
```

## Examples

1. Run `hcloud ManageOneSCHCS ListDeploymentHistorys --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS ListDeploymentHistorys --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "application_id": "value",
    "deployment_id": "value"
  },
  "query": {
    "execute_user_id": "value",
    "id": "value",
    "limit": "value",
    "name": "value",
    "start": "value",
    "status": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS ListDeploymentHistorys --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "historys": [
    {
      "deployment_id": "60bc0a66-9407-4fd4-94e8-60fd7be8f951",
      "end_at": "2020-01-02 00:00:00",
      "execute_user_id": "90ac0a66-9407-4fd4-94e8-60fd7be8f371",
      "execute_user_name": "abc_vdcuser",
      "graph_content": "clob",
      "id": "64f74bf0-486c-4bfb-9f4a-71992addfcf1",
      "name": "task_20200120",
      "start_at": "2020-01-02 00:00:00",
      "status": "SUCCESS",
      "total_time": "122241123",
      "update_user_id": "90ac0a66-9407-4fd4-94e8-60fd7be8f371",
      "update_user_name": "abc_vdcuser"
    }
  ],
  "total": 1
}
```

## Common Error Codes

No built-in error code data for this service.
