# BatchBindMigrationResourceToWorkspace

This API is used to batch associate or disassociate data integration resources with workspaces. The operation type is specified by the **action** field in **workspaces**. If **action** is set to **band**, resources are associated. If **action** is set to **remove**, resources are disassociated.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `POST /v1/{{project_id}}/{{instance_id}}/migration/batch-bind-workspace`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Project-Id
    optional    string    header    Project ID. For details about how to obtain the project ID, see [Project ID and Account ID](projectid_accountid.xml).
    
    This parameter is mandatory for API requests that use AK/SK authentication in multi-project scenarios.
  --instance_id
    required    string    path    DataArts Studio InstanceId.
  --banding_resource_list.[N].resource_id
    required    string    body    Resource ID.
  --banding_resource_list.[N].resource_name
    required    string    body    Resource name.
  --banding_resource_list.[N].workspaces.[N].action
    required    string    body    Operation type. **band** indicates associating resources with workspaces, and **remove** indicates disassociating resources from workspaces.
  --banding_resource_list.[N].workspaces.[N].id
    required    string    body    Workspace ID.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DataArtsStudio BatchBindMigrationResourceToWorkspace --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio BatchBindMigrationResourceToWorkspace --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "banding_resource_list": [
      {
        "resource_id": "b1bb2f10-705b-4124-91b7-b890450cc094",
        "resource_name": "migration_60071039_0618",
        "workspaces": [
          {
            "action": "band",
            "id": "48a90d06914342709b3d7e24ae17de6f"
          }
        ]
      }
    ]
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DataArtsStudio BatchBindMigrationResourceToWorkspace --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
