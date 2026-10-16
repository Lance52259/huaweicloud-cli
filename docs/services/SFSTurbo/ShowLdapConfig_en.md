# ShowLdapConfig

This API is used to query the LDAP configuration.

- Service: SFSTurbo (SFSTurbo)
- API Version: v1
- Request: `GET /v1/{{project_id}}/sfs-turbo/shares/{{share_id}}/fs/ldap`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --share_id
    required    string    path    File system ID
```

## Examples

```bash
hcloud SFSTurbo ShowLdapConfig --cli-profile=profileName --project_id=value --share_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  url
    string    URL of the LDAP server
  base_dn
    string    Base DN
  user_dn
    string    User DN
  filter_condition
    string    Filter criteria. This is a reserved field and is not supported currently.
  vpc_id
    string    This is a reserved field and is not supported currently.
  backup_url
    string    URL of the standby LDAP server.
  schema
    string    LDAP schema. If it is not specified, **RFC2307** is used by default.
  search_timeout
    integer    LDAP search timeout interval, in seconds. If it is not specified, 3 seconds is used by default.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "backup_url": "ldap://192.168.xx.xx:60000",
  "base_dn": "dc=example,dc=com",
  "schema": "RFC2307",
  "search_timeout": 10,
  "url": "ldap://192.168.xx.xx:60000",
  "user_dn": "cn=admin,dc=example,dc=com"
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
