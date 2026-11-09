# UpdatePermRule

This API is used to modify a permission rule.

- Service: SFSTurbo (SFSTurbo)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/sfs-turbo/shares/{{share_id}}/fs/perm-rules/{{rule_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --rule_id
    required    string    path    Permission rule ID
  --share_id
    required    string    path    File system ID
  --rw_type
    optional    string    body    The read/write permission of the object to be authorized.
    
    - **rw**: read and write permission, which is the default option
    
    - **ro**: read-only permission
    
    - **none**: no permission
  --user_type
    optional    string    body    The file system access permission granted to the user of the object to be authorized. The value can be:
    
    - **no_root_squash** (default value): allows any user including root on the client to access the file system as who they are, instead of mapping them to another user.
    
    - **root_squash**: allows root on the client to access the file system as **nfsnobody** and allows a non-root user on the client to access as who they are, instead of being mapped to another user.
    
    - **all_squash**: allows any user on the client to access the file system as **nfsnobody**.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SFSTurbo UpdatePermRule --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SFSTurbo UpdatePermRule --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "rw_type": "string",
    "user_type": "string"
  },
  "path": {
    "project_id": "value",
    "rule_id": "value",
    "share_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SFSTurbo UpdatePermRule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    Permission rule ID
  ip_cidr
    string    IP address or IP address range of the authorized object
  rw_type
    string    Read/write permission of the authorized object.
    
    - **rw**: read and write permission, which is the default option
    
    - **ro**: read-only permission
    
    - **none**: no permission
  user_type
    string    The file system access permission granted to the user of the authorized object. The value can be:
    
    - **no_root_squash**: allows root on the client to access the file system as **root**.
    
    - **root_squash**: allows root on the client to access the file system as **nfsnobody**.
    
    - **all_squash**: allows any user on the client to access the file system as **nfsnobody**. This is the default value.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "id": "1131ed520xxxxxxebedb6e57xxxxxxxx",
  "ip_cidr": "192.32.0.0/16",
  "rw_type": "rw",
  "user_type": "no_root_squash"
}
```
### Error response example (HTTP 400)

```json
{
  "errCode": "SFS.TURBO.0001",
  "errMsg": "Invalid rule id"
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
