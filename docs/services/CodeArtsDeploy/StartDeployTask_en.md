# StartDeployTask

Deploys an application based on the deployment task ID.

- Service: CodeArtsDeploy (CodeArtsDeploy)
- API Version: v2
- Request: `POST /v2/tasks/{{task_id}}/start`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --task_id
    required    string    path    Deployment task ID.
  --params.[N]
    optional    array<string>    body    Parameters transferred during application deployment
  --record_id
    optional    string    body    Deployment ID of the application. You can use record_id to roll back the application to the previous deployment status. Selects the historical deployment record of the application and obtains it from the URL.
  --trigger_source
    optional    string    body    Limits the trigger source of a deployment request. 0 indicates no limit. 1 indicates that deployment can be triggered only by a pipeline.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsDeploy StartDeployTask --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsDeploy StartDeployTask --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "params": [
      {}
    ],
    "record_id": "12e8b0b2a49f4bbea121b6759b2c930d",
    "trigger_source": 0
  },
  "path": {
    "task_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsDeploy StartDeployTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    Deployment record ID.
  task_id
    string    Deployment task ID.
  job_name
    string    Name of the task to be executed.
  app_component_list.[N].task_id
    string    Deployment task ID.
  app_component_list.[N].app_id
    string    AOM application ID.
  app_component_list.[N].app_name
    string    AOM application name.
  app_component_list.[N].comp_id
    string    ID of an AOM application component.
  app_component_list.[N].comp_name
    string    Name of an AOM application component.
  app_component_list.[N].domain_id
    string    Tenant ID.
  app_component_list.[N].region
    string    Specifies the site information.
  app_component_list.[N].state
    string    Whether the AOM application component takes effect. The value 0 indicates initialization. The value 1 indicates that execution is successful and the component has taken effect.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "app_component_list": [],
  "id": "0ee9c8e6a7dc44109541e53c6dccf47c",
  "job_name": "job_0ee9c8e6a7dc44109541e53c6dccf47c_1620810492008",
  "task_id": "d2dc947ec2424d8789bb3984bb3adf45"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
