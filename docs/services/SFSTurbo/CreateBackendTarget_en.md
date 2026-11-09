# CreateBackendTarget

This API is used to add a storage backend for an SFS Turbo file system.

- Service: SFSTurbo (SFSTurbo)
- API Version: v1
- Request: `POST /v1/{{project_id}}/sfs-turbo/shares/{{share_id}}/targets`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --share_id
    required    string    path    File system ID
  --file_system_path
    required    string    body    The name of the interworking directory. SFS Turbo will create a subdirectory with this name in the file system root directory and associate this subdirectory with the storage backend. It must be a directory whose name cannot be found in the file system root directory. The restrictions are as follows:
    - Only letters, digits, underscores (_), hyphens (-), and periods (.) are allowed.
    - Its length cannot exceed 63 characters, and its name cannot be a period (.) or two periods (..).
    - It cannot contain slashes (/), and cannot be the name of a multi-level directory.
  --obs.bucket
    required    string    body    OBS bucket name
  --obs.endpoint
    required    string    body    Name of the region where the bucket belongs
  --obs.attributes.dir_mode
    optional    integer    body    Permissions on the imported directory. Value range: **0** to **777**
    
    The first digit indicates the permissions of the directory owner, and its value ranges from **0** to **7**. The second digit indicates the permissions of the user group to which the directory belongs, and its value ranges from **0** to **7**. The third digit indicates the permissions of other users, and its value ranges from **0** to **7**. The directory owner is specified by UID, and the user group to which the directory belongs is specified by GID. Users who are not the directory owner and not in the user group to which the directory belongs are other users.
    
    Values 4, 2, and 1 indicate the read, write, and execute permissions respectively. The total value between 1 and 7 represents the access permissions. For example, the first digit 7 in 750 indicates that the directory owner has the read, write, and execute permissions on the directory, the second digit 5 indicates that the user group to which the directory belongs has the read and execute permissions on the directory, and the third digit 0 indicates that other users have no permission on the directory.
  --obs.attributes.file_mode
    optional    integer    body    Permissions on the imported file. Value range: **0** to **777**
    
    The first digit indicates the permissions of the file owner, and its value ranges from **0** to **7**. The second digit indicates the permissions of the user group to which the file belongs, and its value ranges from **0** to **7**. The third digit indicates the permissions of other users, and its value ranges from **0** to **7**. The file owner is specified by UID, and the user group to which the file belongs is specified by GID. Users who are not the file owner and not in the user group to which the file belongs are other users.
    
    Values 4, 2, and 1 indicate the read, write, and execute permissions respectively. The total value between 1 and 7 represents the access permissions. For example, the first digit 7 in 750 indicates that the file owner has the read, write, and execute permissions on the file, the second digit 5 indicates that the user group to which the file belongs has the read and execute permissions on the file, and the third digit 0 indicates that other users have no permission on the file.
  --obs.attributes.gid
    optional    integer    body    ID of the user group to which the imported object belongs. The default value is 0. The value ranges from 0 to 4,294,967,294 (2^32 - 2).
  --obs.attributes.uid
    optional    integer    body    ID of the user who imports the object. The default value is 0. The value ranges from 0 to 4,294,967,294 (2^32 - 2).
  --obs.policy.auto_export_policy.events.[N]
    optional    array<string>    body    Type of data automatically exported to the OBS bucket.
  --obs.policy.auto_export_policy.prefix
    optional    string    body    The prefix to be matched in the storage backend.
  --obs.policy.auto_export_policy.suffix
    optional    string    body    The suffix to be matched in the storage backend.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SFSTurbo CreateBackendTarget --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SFSTurbo CreateBackendTarget --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "file_system_path": "string",
    "obs": {
      "attributes": {
        "dir_mode": 0,
        "file_mode": 0,
        "gid": 0,
        "uid": 0
      },
      "bucket": "string",
      "endpoint": "string",
      "policy": {
        "auto_export_policy": {
          "events": [
            {}
          ],
          "prefix": "string",
          "suffix": "string"
        }
      }
    }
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
hcloud SFSTurbo CreateBackendTarget --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 202) fields:

```text
  target_id
    string    Target ID
  creation_time
    string    Time when the target was created
  failure_details.message
    string    Error message
  file_system_path
    string    Name of the interworking directory
  lifecycle
    string    Binding status.
    
    If the returned status is CREATING, you need to call the API for obtaining backend storage details to poll the binding completion status.
    
    If the returned status is AVAILABLE, the backend storage is successfully bound.
    
    If the status is MISCONFIGURED, the backend storage fails to be bound. The DELETING state is not supported currently.
  obs.bucket
    string    OBS bucket name
  obs.endpoint
    string    Name of the region where the bucket belongs
  obs.policy.auto_export_policy.events.[N]
    array<string>    Type of data automatically exported to the OBS bucket.
  obs.policy.auto_export_policy.prefix
    string    The prefix to be matched in the storage backend.
  obs.policy.auto_export_policy.suffix
    string    The suffix to be matched in the storage backend.
  obs.attributes.file_mode
    integer    Permissions on the imported file. Value range: **0** to **777**
    
    The first digit indicates the permissions of the file owner, and its value ranges from **0** to **7**. The second digit indicates the permissions of the user group to which the file belongs, and its value ranges from **0** to **7**. The third digit indicates the permissions of other users, and its value ranges from **0** to **7**. The file owner is specified by UID, and the user group to which the file belongs is specified by GID. Users who are not the file owner and not in the user group to which the file belongs are other users.
    
    Values 4, 2, and 1 indicate the read, write, and execute permissions respectively. The total value between 1 and 7 represents the access permissions. For example, the first digit 7 in 750 indicates that the file owner has the read, write, and execute permissions on the file, the second digit 5 indicates that the user group to which the file belongs has the read and execute permissions on the file, and the third digit 0 indicates that other users have no permission on the file.
  obs.attributes.dir_mode
    integer    Permissions on the imported directory. Value range: **0** to **777**
    
    The first digit indicates the permissions of the directory owner, and its value ranges from **0** to **7**. The second digit indicates the permissions of the user group to which the directory belongs, and its value ranges from **0** to **7**. The third digit indicates the permissions of other users, and its value ranges from **0** to **7**. The directory owner is specified by UID, and the user group to which the directory belongs is specified by GID. Users who are not the directory owner and not in the user group to which the directory belongs are other users.
    
    Values 4, 2, and 1 indicate the read, write, and execute permissions respectively. The total value between 1 and 7 represents the access permissions. For example, the first digit 7 in 750 indicates that the directory owner has the read, write, and execute permissions on the directory, the second digit 5 indicates that the user group to which the directory belongs has the read and execute permissions on the directory, and the third digit 0 indicates that other users have no permission on the directory.
  obs.attributes.uid
    integer    ID of the user who imports the object. The default value is 0. The value ranges from 0 to 4,294,967,294 (2^32 - 2).
  obs.attributes.gid
    integer    ID of the user group to which the imported object belongs. The default value is 0. The value ranges from 0 to 4,294,967,294 (2^32 - 2).
```

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "creation_time": "2023-11-19T04:02:03",
  "file_system_path": "sfsturboDirName",
  "lifecycle": "CREATING",
  "obs": {
    "bucket": "myBucket",
    "endpoint": "obs.region.example.com"
  },
  "target_id": "00000334-xxxx-402d-a5d4-bxxxxx87b939"
}
```
### Error response example (HTTP 400)

```json
{
  "errCode": "SFS.TURBO.0001",
  "errMsg": "request path/body parameters invalid"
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
