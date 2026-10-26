# ListDeploymentTasks

Query details about a historical execution record of a deployment task.

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /rest/application/v3.0/applications/{{application_id}}/deployments/{{deployment_id}}/historys/{{history_id}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS ListDeploymentTasks --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS ListDeploymentTasks --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneSCHCS ListDeploymentTasks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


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
