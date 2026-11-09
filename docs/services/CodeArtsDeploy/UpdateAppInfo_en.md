# UpdateAppInfo

This API is used to update an application.

- Service: CodeArtsDeploy (CodeArtsDeploy)
- API Version: v2
- Request: `PUT /v1/applications`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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
  --agency_urn
    optional    string    body    agency URN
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
  --group_id
    optional    string    body    Application group ID
  --slave_cluster_id
    optional    string    body    Custom slave resource pool ID
  --slave_resource_type
    optional    string    body    slave resource type
  --timeout
    optional    integer    body    Task execution timeout duration
  --trigger.artifact_source_system
    optional    string    body    When a task can be triggered only by the pipeline, source information transferred by the pipeline only supports CodeArts Artifact.
  --trigger.artifact_type
    optional    string    body    When a task can be triggered only by the pipeline, the artifact type is generic and docker for the pipeline source.
  --trigger.trigger_source
    optional    string    body    Scenario where a deployment task can be executed. 0: All execution requests can be triggered. 1: Only pipeline can be triggered.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsDeploy UpdateAppInfo --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsDeploy UpdateAppInfo --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "agency_urn": "string",
    "arrange_infos": [
      {
        "deploy_system": "deployTemplate",
        "id": "string",
        "operation_list": [
          {
            "code": "string",
            "description": "string",
            "entrance": "string",
            "id": "string",
            "module_id": "string",
            "name": "string",
            "params": "string",
            "version": "string"
          }
        ],
        "template_id": "string"
      }
    ],
    "create_type": "template",
    "description": "string",
    "group_id": "string",
    "id": "42cf463ae2ab4c2e9825a8932874782f",
    "is_draft": true,
    "name": "templateTest",
    "project_id": "6039d4480efc4dddb178abff98719913",
    "slave_cluster_id": "9fee11a3722749598cd8468311e082d9",
    "slave_resource_type": "string",
    "timeout": 0,
    "trigger": {
      "artifact_source_system": "string",
      "artifact_type": "string",
      "trigger_source": "string"
    }
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsDeploy UpdateAppInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
