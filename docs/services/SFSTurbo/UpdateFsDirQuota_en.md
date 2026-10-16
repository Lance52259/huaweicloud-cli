# UpdateFsDirQuota

This API is used to update quotas of a directory.

- Service: SFSTurbo (SFSTurbo)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/sfs-turbo/shares/{{share_id}}/fs/dir-quota`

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
    required    string    body    Valid full path of an existing directory
  --capacity
    optional    integer    body    The capacity limit of the directory, in MB. If it is not specified, default value **0** will be used. If it is set to **0**, data cannot be written to the directory. Use **capacity** or **quota**, or both.
  --inode
    optional    integer    body    The quantity limit of inodes. If it is not specified, default value **0** will be used. If it is set to **0**, data cannot be written to the directory. Use **capacity** or **quota**, or both.
```

## Examples

1. Run `hcloud SFSTurbo UpdateFsDirQuota --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SFSTurbo UpdateFsDirQuota --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "capacity": 1,
    "inode": 1,
    "path": "value"
  },
  "path": {
    "project_id": "value",
    "share_id": "value"
  }
}
```

```bash
hcloud SFSTurbo UpdateFsDirQuota --cli-profile=profileName --cli-jsonInput=request.json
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
    integer    Used space of the directory, in MB. This field is returned only for 1,000 MB/s/TiB, 500 MB/s/TiB, 250 MB/s/TiB, 125 MB/s/TiB, 40 MB/s/TiB, and 20 MB/s/TiB file systems.
  used_inode
    integer    Number of inodes used in the directory. This field is returned only for 1,000 MB/s/TiB, 500 MB/s/TiB, 250 MB/s/TiB, 125 MB/s/TiB, 40 MB/s/TiB, and 20 MB/s/TiB file systems.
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
### Error response example (HTTP 403)

```json
{
  "errCode": "SFS.TURBO.0113",
  "errMsg": "dir not create quota"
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
