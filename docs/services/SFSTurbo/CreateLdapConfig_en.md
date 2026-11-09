# CreateLdapConfig

This API is used to bind to an LDAP server.

- Service: SFSTurbo (SFSTurbo)
- API Version: v1
- Request: `POST /v1/{{project_id}}/sfs-turbo/shares/{{share_id}}/fs/ldap`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --share_id
    required    string    path    File system ID
  --base_dn
    required    string    body    Base DN
  --url
    required    string    body    URL of the LDAP server. The format is *ldap://{ip_address}:{port_number}* or *ldaps://{ip_address}:{port_number}*, for example, **ldap://192.168.xx.xx:60000**.
  --backup_url
    optional    string    body    URL of the standby LDAP server. The format is *ldap://{ip_address}:{port_number}* or *ldaps://{ip_address}:{port_number}*, for example, **ldap://192.168.xx.xx:60000**.
  --filter_condition
    optional    string    body    Filter criteria. This is a reserved field and is not supported currently.
  --password
    optional    string    body    LDAP authentication password
  --schema
    optional    string    body    LDAP schema. If it is not specified, **RFC2307** is used by default.
  --search_timeout
    optional    integer    body    LDAP search timeout interval, in seconds. If it is not specified, 3 seconds is used by default.
  --user_dn
    optional    string    body    User DN
  --vpc_id
    optional    string    body    ID of the VPC which the specified LDAP server can be connected to. This is a reserved field and is not supported currently.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SFSTurbo CreateLdapConfig --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SFSTurbo CreateLdapConfig --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "backup_url": "ldap://192.168.xx.xx:60000",
    "base_dn": "dc=example,dc=com",
    "filter_condition": "string",
    "password": "pwdxxxxxx",
    "schema": "string",
    "search_timeout": 10,
    "url": "ldap://192.168.xx.xx:60000",
    "user_dn": "cn=admin,dc=example,dc=com",
    "vpc_id": "26f6b565-xxxx-XXXX-xxxx-03f0bd975433"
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
hcloud SFSTurbo CreateLdapConfig --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  jobId
    string    ID of an asynchronous LDAP task. You can query the task execution status by calling the API for querying details about a task.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "jobId": "72362dxxxxa04d419dbd5e6d9fe5xxxx"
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
