# UpdateShareFolderAssignment

Adds or removes shared directory members in batches.

- Service: WorkspaceApp (WorkspaceApp)
- API Version: v1
- Request: `POST /v1/{{project_id}}/persistent-storages/{{storage_id}}/actions/assign-share-folder`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --storage_id
    required    string    path    WKS storage ID.
  --storage_claim_id
    required    string    body    Workspace storage directory declaration ID.
  --add_items.[N].attach
    optional    string    body    Target.
  --add_items.[N].attach_type
    optional    string    body    Associated object type.
    **USER**: user
    **USER_GROUP**: user group
  --add_items.[N].policy_statement_id
    optional    string    body    Policy ID.
  --del_items.[N].attach
    optional    string    body    Objective.
  --del_items.[N].attach_type
    optional    string    body    Associated object type.
    **USER**: user
    **USER_GROUP**: user group
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud WorkspaceApp UpdateShareFolderAssignment --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WorkspaceApp UpdateShareFolderAssignment --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "add_items": [
      {
        "attach": "USER001@local.com",
        "attach_type": "USER",
        "policy_statement_id": "1"
      }
    ],
    "del_items": [
      {
        "attach": "USER001***@local.com",
        "attach_type": "USER"
      }
    ],
    "storage_claim_id": "xxx-xxx-x-xxx"
  },
  "path": {
    "project_id": "value",
    "storage_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud WorkspaceApp UpdateShareFolderAssignment --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
