# CreateFsDir

This API is used to create a directory.

- Service: SFSTurbo (SFSTurbo)
- API Version: v1
- Request: `POST /v1/{{project_id}}/sfs-turbo/shares/{{share_id}}/fs/dir`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --share_id
    required    string    path    File system ID
  --path
    required    string    body    Valid full path of an existing directory
  --gid
    optional    integer    body    ID of the user group to which the directory belongs. The default value is **0**. The value ranges from **0** to **4,294,967,294** (2^32-2).
  --mode
    optional    integer    body    Directory permissions, which range from **0** to **777***. The default value is **755**. The first digit indicates the permissions of the directory owner, and its value ranges from **0** to **7**. The second digit indicates the permissions of the user group to which the directory belongs, and its value ranges from **0** to **7**. The third digit indicates the permissions of other users, and its value ranges from **0** to **7**. The directory owner is specified by UID, and the user group to which the directory belongs is specified by GID. Users who are not the directory owner and not in the user group to which the directory belongs are other users. For example, in 755, the first digit 7 indicates that the directory owner has the read, write, and execute permissions on the directory, the second digit 5 indicates that the user group to which the directory belongs has the read and execute permissions on the directory, and the third digit 5 indicates that other users have the read and execute permissions on the directory.
  --uid
    optional    integer    body    ID of the directory owner. The default value is **0**. The value ranges from **0** to **4,294,967,294** (2^32-2).
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SFSTurbo CreateFsDir --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SFSTurbo CreateFsDir --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "gid": 0,
    "mode": 0,
    "path": "string",
    "uid": 0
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
hcloud SFSTurbo CreateFsDir --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Error response example (HTTP 400)

```json
{
  "errCode": "SFS.TURBO.0122",
  "errMsg": "invalid mode"
}
```
### Error response example (HTTP 409)

```json
{
  "errCode": "SFS.TURBO.0114",
  "errMsg": "path already exist"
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
