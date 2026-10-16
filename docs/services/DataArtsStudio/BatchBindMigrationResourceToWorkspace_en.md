# BatchBindMigrationResourceToWorkspace

This API is used to batch associate or disassociate data integration resources with workspaces. The operation type is specified by the **action** field in **workspaces**. If **action** is set to **band**, resources are associated. If **action** is set to **remove**, resources are disassociated.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `POST /v1/{{project_id}}/{{instance_id}}/migration/batch-bind-workspace`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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

1. Run `hcloud DataArtsStudio BatchBindMigrationResourceToWorkspace --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio BatchBindMigrationResourceToWorkspace --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "banding_resource_list": [
      {
        "resource_id": "value",
        "resource_name": "value",
        "workspaces": [
          {
            "action": "value",
            "id": "value"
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

```bash
hcloud DataArtsStudio BatchBindMigrationResourceToWorkspace --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
