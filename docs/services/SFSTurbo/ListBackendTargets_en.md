# ListBackendTargets

This API is used to query backend targets of a file system.

- Service: SFSTurbo (SFSTurbo)
- API Version: v1
- Request: `GET /v1/{{project_id}}/sfs-turbo/shares/{{share_id}}/targets`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --share_id
    required    string    path    File system ID
  --limit
    optional    integer    query    Number of targets returned in the list
  --marker
    optional    string    query    Query offset
```

## Examples

```bash
hcloud SFSTurbo ListBackendTargets --cli-profile=profileName --project_id=value --share_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    Number of backend targets
  targets.[N].target_id
    string    Target ID
  targets.[N].creation_time
    string    Time when the target was created
  targets.[N].file_system_path
    string    Name of the interworking directory
  targets.[N].failure_details.message
    string    Error message
  targets.[N].lifecycle
    string    Target status
  targets.[N].obs.bucket
    string    OBS bucket name
  targets.[N].obs.endpoint
    string    Name of the region where the bucket belongs
  targets.[N].obs.policy.auto_export_policy.events.[N]
    array<string>    Type of data automatically exported to the OBS bucket.
  targets.[N].obs.policy.auto_export_policy.prefix
    string    The prefix to be matched in the storage backend.
  targets.[N].obs.policy.auto_export_policy.suffix
    string    The suffix to be matched in the storage backend.
  targets.[N].obs.attributes.file_mode
    integer    Permissions on the imported file. Value range: **0** to **777**
    
    The first digit indicates the permissions of the file owner, and its value ranges from **0** to **7**. The second digit indicates the permissions of the user group to which the file belongs, and its value ranges from **0** to **7**. The third digit indicates the permissions of other users, and its value ranges from **0** to **7**. The file owner is specified by UID, and the user group to which the file belongs is specified by GID. Users who are not the file owner and not in the user group to which the file belongs are other users.
    
    Values 4, 2, and 1 indicate the read, write, and execute permissions respectively. The total value between 1 and 7 represents the access permissions. For example, the first digit 7 in 750 indicates that the file owner has the read, write, and execute permissions on the file, the second digit 5 indicates that the user group to which the file belongs has the read and execute permissions on the file, and the third digit 0 indicates that other users have no permission on the file.
  targets.[N].obs.attributes.dir_mode
    integer    Permissions on the imported directory. Value range: **0** to **777**
    
    The first digit indicates the permissions of the directory owner, and its value ranges from **0** to **7**. The second digit indicates the permissions of the user group to which the directory belongs, and its value ranges from **0** to **7**. The third digit indicates the permissions of other users, and its value ranges from **0** to **7**. The directory owner is specified by UID, and the user group to which the directory belongs is specified by GID. Users who are not the directory owner and not in the user group to which the directory belongs are other users.
    
    Values 4, 2, and 1 indicate the read, write, and execute permissions respectively. The total value between 1 and 7 represents the access permissions. For example, the first digit 7 in 750 indicates that the directory owner has the read, write, and execute permissions on the directory, the second digit 5 indicates that the user group to which the directory belongs has the read and execute permissions on the directory, and the third digit 0 indicates that other users have no permission on the directory.
  targets.[N].obs.attributes.uid
    integer    ID of the user who imports the object. The default value is 0. The value ranges from 0 to 4,294,967,294 (2^32 - 2).
  targets.[N].obs.attributes.gid
    integer    ID of the user group to which the imported object belongs. The default value is 0. The value ranges from 0 to 4,294,967,294 (2^32 - 2).
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 1,
  "targets": [
    {
      "creation_time": "2023-10-10T12:02:03",
      "file_system_path": "sfsturboDirName",
      "obs": {
        "bucket": "myBucket",
        "endpoint": "obs.region.example.com"
      },
      "target_id": "00000334-xxxx-402d-a5d4-bxxxxx87b939"
    }
  ]
}
```
### Error response example (HTTP 404)

```json
{
  "errCode": "SFS.TURBO.0002",
  "errMsg": "share not exist"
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
