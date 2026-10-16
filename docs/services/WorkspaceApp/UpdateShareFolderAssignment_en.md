# UpdateShareFolderAssignment

Adds or removes shared directory members in batches.

- Service: WorkspaceApp (WorkspaceApp)
- API Version: v1
- Request: `POST /v1/{{project_id}}/persistent-storages/{{storage_id}}/actions/assign-share-folder`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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

1. Run `hcloud WorkspaceApp UpdateShareFolderAssignment --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WorkspaceApp UpdateShareFolderAssignment --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "add_items": [
      {
        "attach": "value",
        "attach_type": "value",
        "policy_statement_id": "value"
      }
    ],
    "del_items": [
      {
        "attach": "value",
        "attach_type": "value"
      }
    ],
    "storage_claim_id": "value"
  },
  "path": {
    "project_id": "value",
    "storage_id": "value"
  }
}
```

```bash
hcloud WorkspaceApp UpdateShareFolderAssignment --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
