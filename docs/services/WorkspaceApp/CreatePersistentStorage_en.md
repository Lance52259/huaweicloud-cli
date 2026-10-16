# CreatePersistentStorage

Creates Workspace storage. Currently, only SFS 3.0 Capacity-Oriented file systems can be created.

- Service: WorkspaceApp (WorkspaceApp)
- API Version: v1
- Request: `POST /v1/{{project_id}}/persistent-storages`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --name
    required    string    body    WKS storage name, which must meet the following requirements:
    1. The name can contain visible characters or spaces but cannot contain only spaces.
    2. The value contains 1 to 128 characters.
  --storage_metadata.storage_class
    required    string    body    Storage type.
    **sfs**: SFS 3.0 storage
  --storage_metadata.storage_handle
    required    string    body    SFS file system name.
```

## Examples

```bash
hcloud WorkspaceApp CreatePersistentStorage --cli-profile=profileName --project_id=value --name=value --storage_metadata.storage_class=value --storage_metadata.storage_handle=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    WKS storage ID.
  name
    string    Name.
  storage_metadata.storage_handle
    string    SFS file system name.
  storage_metadata.storage_class
    string    Storage type.
    **sfs**: SFS 3.0 storage
  storage_metadata.name
    string    Name.
  storage_metadata.region
    string    Region.
  storage_metadata.export_location
    string    URL: **protocol://[bucket-name].sfs3.[region-name].myhuaweicloud.com:port**.
  create_time
    string    Creation time.
  user_claim_count
    integer    Number of personal directory statements.
  share_claim_count
    integer    Number of shared directory declarations.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "create_time": "2023-06-08T06:50:39.704Z",
  "id": 560329060530520064,
  "name": "user-file-persistent",
  "share_claim_count": 0,
  "storage_metadata": {
    "export_location": "https://sfs3.cn*****.huaweicloud.com:443",
    "name": "sfs-tmp",
    "region": "cn-north-5",
    "storage_class": "sfs",
    "storage_handle": "sfs-tmp"
  },
  "user_claim_count": 0
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
