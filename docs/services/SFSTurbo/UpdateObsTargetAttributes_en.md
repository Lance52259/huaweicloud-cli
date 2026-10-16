# UpdateObsTargetAttributes

This API is used to update the properties of a storage backend.

- Service: SFSTurbo (SFSTurbo)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/sfs-turbo/shares/{{share_id}}/targets/{{target_id}}/attributes`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --share_id
    required    string    path    File system ID
  --target_id
    required    string    path    ID of the storage backend
  --attributes.dir_mode
    optional    integer    body    Permissions on the imported directory. Value range: **0** to **777**
    
    The first digit indicates the permissions of the directory owner, and its value ranges from **0** to **7**. The second digit indicates the permissions of the user group to which the directory belongs, and its value ranges from **0** to **7**. The third digit indicates the permissions of other users, and its value ranges from **0** to **7**. The directory owner is specified by UID, and the user group to which the directory belongs is specified by GID. Users who are not the directory owner and not in the user group to which the directory belongs are other users.
    
    Values 4, 2, and 1 indicate the read, write, and execute permissions respectively. The total value between 1 and 7 represents the access permissions. For example, the first digit 7 in 750 indicates that the directory owner has the read, write, and execute permissions on the directory, the second digit 5 indicates that the user group to which the directory belongs has the read and execute permissions on the directory, and the third digit 0 indicates that other users have no permission on the directory.
  --attributes.file_mode
    optional    integer    body    Permissions on the imported file. Value range: **0** to **777**
    
    The first digit indicates the permissions of the file owner, and its value ranges from **0** to **7**. The second digit indicates the permissions of the user group to which the file belongs, and its value ranges from **0** to **7**. The third digit indicates the permissions of other users, and its value ranges from **0** to **7**. The file owner is specified by UID, and the user group to which the file belongs is specified by GID. Users who are not the file owner and not in the user group to which the file belongs are other users.
    
    Values 4, 2, and 1 indicate the read, write, and execute permissions respectively. The total value between 1 and 7 represents the access permissions. For example, the first digit 7 in 750 indicates that the file owner has the read, write, and execute permissions on the file, the second digit 5 indicates that the user group to which the file belongs has the read and execute permissions on the file, and the third digit 0 indicates that other users have no permission on the file.
  --attributes.gid
    optional    integer    body    ID of the user group to which the imported object belongs. The default value is 0. The value ranges from 0 to 4,294,967,294 (2^32 - 2).
  --attributes.uid
    optional    integer    body    ID of the user who imports the object. The default value is 0. The value ranges from 0 to 4,294,967,294 (2^32 - 2).
```

## Examples

1. Run `hcloud SFSTurbo UpdateObsTargetAttributes --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SFSTurbo UpdateObsTargetAttributes --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "attributes": {
      "dir_mode": 1,
      "file_mode": 1,
      "gid": 1,
      "uid": 1
    }
  },
  "path": {
    "project_id": "value",
    "share_id": "value",
    "target_id": "value"
  }
}
```

```bash
hcloud SFSTurbo UpdateObsTargetAttributes --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  target_id
    string    ID of the storage backend
  attributes.file_mode
    integer    Permissions on the imported file. Value range: **0** to **777**
    
    The first digit indicates the permissions of the file owner, and its value ranges from **0** to **7**. The second digit indicates the permissions of the user group to which the file belongs, and its value ranges from **0** to **7**. The third digit indicates the permissions of other users, and its value ranges from **0** to **7**. The file owner is specified by UID, and the user group to which the file belongs is specified by GID. Users who are not the file owner and not in the user group to which the file belongs are other users.
    
    Values 4, 2, and 1 indicate the read, write, and execute permissions respectively. The total value between 1 and 7 represents the access permissions. For example, the first digit 7 in 750 indicates that the file owner has the read, write, and execute permissions on the file, the second digit 5 indicates that the user group to which the file belongs has the read and execute permissions on the file, and the third digit 0 indicates that other users have no permission on the file.
  attributes.dir_mode
    integer    Permissions on the imported directory. Value range: **0** to **777**
    
    The first digit indicates the permissions of the directory owner, and its value ranges from **0** to **7**. The second digit indicates the permissions of the user group to which the directory belongs, and its value ranges from **0** to **7**. The third digit indicates the permissions of other users, and its value ranges from **0** to **7**. The directory owner is specified by UID, and the user group to which the directory belongs is specified by GID. Users who are not the directory owner and not in the user group to which the directory belongs are other users.
    
    Values 4, 2, and 1 indicate the read, write, and execute permissions respectively. The total value between 1 and 7 represents the access permissions. For example, the first digit 7 in 750 indicates that the directory owner has the read, write, and execute permissions on the directory, the second digit 5 indicates that the user group to which the directory belongs has the read and execute permissions on the directory, and the third digit 0 indicates that other users have no permission on the directory.
  attributes.uid
    integer    ID of the user who imports the object. The default value is 0. The value ranges from 0 to 4,294,967,294 (2^32 - 2).
  attributes.gid
    integer    ID of the user group to which the imported object belongs. The default value is 0. The value ranges from 0 to 4,294,967,294 (2^32 - 2).
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "attributes": {
    "dir_mode": 640,
    "file_mode": 750,
    "gid": 0,
    "uid": 0
  },
  "target_id": "00000334-xxxx-402d-a5d4-bxxxxx87b939"
}
```
### Error response example (HTTP 404)

```json
{
  "errCode": "SFS.TURBO.0126",
  "errMsg": "target not found, not bound yet"
}
```
### Error response example (HTTP 500)

```json
{
  "errCode": "SFS.TURBO.0005",
  "errMsg": "internal server error"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
