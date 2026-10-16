# ListPermRules

This API is used to query the permission rules of a file system.

- Service: SFSTurbo (SFSTurbo)
- API Version: v1
- Request: `GET /v1/{{project_id}}/sfs-turbo/shares/{{share_id}}/fs/perm-rules`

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
    optional    integer    query    Number of returned permission rules.
  --offset
    optional    integer    query    Offset of the returned permission rule.
```

## Examples

```bash
hcloud SFSTurbo ListPermRules --cli-profile=profileName --project_id=value --share_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  rules.[N].id
    string    Permission rule ID
  rules.[N].ip_cidr
    string    IP address or IP address range of the authorized object
  rules.[N].rw_type
    string    Read/write permission of the authorized object.
    
    - **rw**: read and write permission, which is the default option
    
    - **ro**: read-only permission
    
    - **none**: no permission
  rules.[N].user_type
    string    The file system access permission granted to the user of the authorized object. The value can be:
    
    - **no_root_squash**: allows root on the client to access the file system as **root**.
    
    - **root_squash**: allows root on the client to access the file system as **nfsnobody**.
    
    - **all_squash**: allows any user on the client to access the file system as **nfsnobody**. This is the default value.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "rules": [
    {
      "id": "1131ed520xxxxxxebedb6e57xxxxxxxx",
      "ip_cidr": "192.168.xx.xx/16",
      "rw_type": "rw",
      "user_type": "no_root_squash"
    },
    {
      "id": "1231ed520xxxxxxebedb6e57xxxxxxxx",
      "ip_cidr": "192.32.xx.xx/16",
      "rw_type": "rw",
      "user_type": "no_root_squash"
    }
  ]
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
