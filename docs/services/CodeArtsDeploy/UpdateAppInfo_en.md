# UpdateAppInfo

This API is used to update an application.

- Service: CodeArtsDeploy (CodeArtsDeploy)
- API Version: v2
- Request: `PUT /v1/applications`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --create_type
    required    string    body    Creation type. template: Create an application using a template.
  --id
    required    string    body    Application ID
  --is_draft
    required    boolean    body    Whether the application is in draft status
  --name
    required    string    body    Application name
  --project_id
    required    string    body    Project ID
  --arrange_infos.[N].deploy_system
    optional    string    body    Deployment system. deployTemplate: Deployment template.
  --arrange_infos.[N].id
    optional    string    body    Deployment task ID
  --arrange_infos.[N].operation_list.[N].code
    optional    string    body    Download URL
  --arrange_infos.[N].operation_list.[N].description
    optional    string    body    Description
  --arrange_infos.[N].operation_list.[N].entrance
    optional    string    body    Entry Function
  --arrange_infos.[N].operation_list.[N].id
    optional    string    body    Step ID
  --arrange_infos.[N].operation_list.[N].module_id
    optional    string    body    Module ID
  --arrange_infos.[N].operation_list.[N].name
    optional    string    body    Step name
  --arrange_infos.[N].operation_list.[N].params
    optional    string    body    Detailed definition of step
  --arrange_infos.[N].operation_list.[N].version
    optional    string    body    Version
  --arrange_infos.[N].template_id
    optional    string    body    Template ID
  --description
    optional    string    body    Description
  --slave_cluster_id
    optional    string    body    Custom slave resource pool ID
  --trigger.artifact_source_system
    optional    string    body    When a task can be triggered only by the pipeline, source information transferred by the pipeline only supports CodeArts Artifact.
  --trigger.artifact_type
    optional    string    body    When a task can be triggered only by the pipeline, the artifact type is generic and docker for the pipeline source.
  --trigger.trigger_source
    optional    string    body    Scenario where a deployment task can be executed. 0: All execution requests can be triggered. 1: Only pipeline can be triggered.
```

## Examples

1. Run `hcloud CodeArtsDeploy UpdateAppInfo --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsDeploy UpdateAppInfo --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "arrange_infos": [
      {
        "deploy_system": "value",
        "id": "value",
        "operation_list": [
          {
            "code": "value",
            "description": "value",
            "entrance": "value",
            "id": "value",
            "module_id": "value",
            "name": "value",
            "params": "value",
            "version": "value"
          }
        ],
        "template_id": "value"
      }
    ],
    "create_type": "value",
    "description": "value",
    "id": "value",
    "is_draft": true,
    "name": "value",
    "project_id": "value",
    "slave_cluster_id": "value",
    "trigger": {
      "artifact_source_system": "value",
      "artifact_type": "value",
      "trigger_source": "value"
    }
  }
}
```

```bash
hcloud CodeArtsDeploy UpdateAppInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  status
    string    Request success or failure status
  result.id
    string    Application ID
  result.name
    string    Application Name
  result.region
    string    Region
  result.arrange_infos.[N].id
    string    task ID
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": {
    "arrange_infos": [
      {
        "id": "e700f15965694253940502911220d76b"
      }
    ],
    "id": "e700f15965694253940502911220d76b",
    "name": "testApp",
    "region": "cn-north-7"
  },
  "status": "success"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
