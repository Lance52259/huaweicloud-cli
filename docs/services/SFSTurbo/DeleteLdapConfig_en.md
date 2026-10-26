# DeleteLdapConfig

This API is used to delete the LDAP configuration.

- Service: SFSTurbo (SFSTurbo)
- API Version: v1
- Request: `DELETE /v1/{{project_id}}/sfs-turbo/shares/{{share_id}}/fs/ldap`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --share_id
    required    string    path    File system ID
```

## Examples

```bash
hcloud SFSTurbo DeleteLdapConfig --cli-profile=profileName --project_id=value --share_id=value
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
