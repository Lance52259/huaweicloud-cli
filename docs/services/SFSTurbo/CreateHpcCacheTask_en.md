# CreateHpcCacheTask

This API is used to create an import or export task.

- Service: SFSTurbo (SFSTurbo)
- API Version: v1
- Request: `POST /v1/{{project_id}}/sfs-turbo/{{share_id}}/hpc-cache/task`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --share_id
    required    string    path    File system ID
  --dest_target
    required    string    body    Keep the same as **src_target**.
  --src_target
    required    string    body    Name of the interworking directory
  --type
    required    string    body    Task type, which can be **import** (additional metadata import), **import_metadata** (quick import), **preload** (data preload), or **export** (export).
    
    **import**: Object metadata, including the name, size, and last modified time, as well as the additional metadata like uid, gid, and mode previously exported from SFS Turbo will all be imported.
    
    **import_metadata**: Only the object metadata, including the name, size, and last modified time will be imported. After the import, SFS Turbo will, by default, generate the additional metadata.
    
    **preload**: Both the metadata and data will be imported. The metadata includes only the object metadata. Additional metadata like uid, gid, and mode will not be imported.
    
    **export**: SFS Turbo will export to the OBS bucket the files created in the interworking directory as well as the data previously imported from OBS and then modified in SFS Turbo.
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
  --dest_prefix
    optional    string    body    Keep the same as **src_prefix**.
  --src_prefix
    optional    string    body    The source path prefix specified in a data import or export task. Do not include the OBS bucket name for an import task, and do not include the name of the interworking directory for an export task.
    
    If **import**, **import_metadata**, or **preload** is specified for **type**, specify a relative path prefix in the OBS bucket.
    If **export** is specified for **type**, specify a relative path prefix under file_system_path in the file system.
    
    If this parameter is not specified, a data import task will import all objects from the OBS bucket, and a data export task will export all files in the interworking directory to the bucket. The restrictions are as follows:
    - It can contain 1 to 1,024 characters.
    - It cannot contain the following characters: \:*?"<>|
    - It cannot start or end with a period (.).
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SFSTurbo CreateHpcCacheTask --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SFSTurbo CreateHpcCacheTask --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "attributes": {
      "dir_mode": 0,
      "file_mode": 0,
      "gid": 0,
      "uid": 0
    },
    "dest_prefix": "string",
    "dest_target": "string",
    "src_prefix": "string",
    "src_target": "string",
    "type": "import"
  },
  "path": {
    "project_id": "value",
    "share_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SFSTurbo CreateHpcCacheTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 202) fields:

```text
  task_id
    string    Task ID
```

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "task_id": "7bd2a9b6-xxxx-4605-xxxx-512d636001b0"
}
```
### Error response example (HTTP 400)

```json
{
  "errCode": "SFS.TURBO.0001",
  "errMsg": "parameter error"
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
