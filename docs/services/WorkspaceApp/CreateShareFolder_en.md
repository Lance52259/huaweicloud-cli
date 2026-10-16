# CreateShareFolder

Creates a shared storage directory.

- Service: WorkspaceApp (WorkspaceApp)
- API Version: v1
- Request: `POST /v1/{{project_id}}/persistent-storages/{{storage_id}}/actions/create-share-folder`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --storage_id
    required    string    path    WKS storage ID.
  --folder_name
    optional    string    body    - Only single-level folders can be created.
    - A folder name can contain only letters, digits, spaces, underscores (_), and hyphens (-).
    - The name cannot exceed 32 characters.
    - The value cannot contain only spaces or start with a space.
```

## Examples

```bash
hcloud WorkspaceApp CreateShareFolder --cli-profile=profileName --project_id=value --storage_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  storage_claim_id
    string    WKS storage directory declaration ID.
  folder_path
    string    Storage object path.
    Note: **path** indicates the complete path of an object in the system.
    For example, the following directory structure exists in the system:
    SFS-Tmp:
    └─shares
      ├─image
      └─video
    Image path: **shares/image/**
    Video path: **shares/video/**
  delimiter
    string    Path separator.
  claim_mode
    string    Type of the storage declaration.
    **USER**: user directory
    **SHARE**: shared directory
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "claim_mode": "SHARE",
  "delimiter": "/",
  "folder_path": "shares/video/",
  "storage_claim_id": 569314983280640000
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
