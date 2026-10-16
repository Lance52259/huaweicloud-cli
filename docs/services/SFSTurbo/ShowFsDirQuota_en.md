# ShowFsDirQuota

This API is used to update quotas of a directory. The **used_capacity** and **used_inode** obtained may not be the latest.

- Service: SFSTurbo (SFSTurbo)
- API Version: v1
- Request: `GET /v1/{{project_id}}/sfs-turbo/shares/{{share_id}}/fs/dir-quota`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --share_id
    required    string    path    File system ID
  --path
    required    string    query    Valid full path of an existing directory
```

## Examples

```bash
hcloud SFSTurbo ShowFsDirQuota --cli-profile=profileName --project_id=value --share_id=value --path=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  path
    string    Valid full path of an existing directory
  capacity
    integer    Size of the directory, in MB
  inode
    integer    Maximum number of inodes allowed in the directory
  used_capacity
    integer    Used space of the directory, in MB. This field is returned only for 1,000 MB/s/TiB, 500 MB/s/TiB, 250 MB/s/TiB, 125 MB/s/TiB, 40 MB/s/TiB, and 20 MB/s/TiB file systems. The returned data may not be the latest.
  used_inode
    integer    Number of inodes used in the directory. This field is returned only for 1,000 MB/s/TiB, 500 MB/s/TiB, 250 MB/s/TiB, 125 MB/s/TiB, 40 MB/s/TiB, and 20 MB/s/TiB file systems. The returned data may not be the latest.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "capacity": 1024,
  "inode": 100000,
  "path": "/data/test"
}
```
### Error response example (HTTP 400)

```json
{
  "errCode": "SFS.TURBO.0102",
  "errMsg": "Path is not directory"
}
```
### Error response example (HTTP 500)

```json
{
  "errCode": "SFS.TURBO.0005",
  "errMsg": "Internal server error"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
