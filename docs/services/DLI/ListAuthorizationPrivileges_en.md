# ListAuthorizationPrivileges

This API is used to view the permissions granted to a user.

- Service: DLI (DLI)
- API Version: v1
- Request: `GET /v1.0/{{project_id}}/authorization/privileges`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --object
    required    string    query    Authorization object, which corresponds to object in the authorization API. "jobs.flink.fink job ID", data in the specified job will be queried. groups. Package group name, data in the specified package group will be queried. resources.Package name, data in the specified package will be queried.
```

## Examples

```bash
hcloud DLI ListAuthorizationPrivileges --cli-profile=profileName --project_id=value --object=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    Object type
  is_success
    boolean    Success flag.
  message
    string    Response information.
  object_name
    string    Object name.
  object_type
    string    Object type
  privileges.[N].is_admin
    boolean    Whether the user is an administrator.
  privileges.[N].object
    string    Authorization object, which corresponds to object in the permission assignment API.
  privileges.[N].privileges.[N]
    array<string>    Permission of the user on the database.
  privileges.[N].user_name
    string    Name of the user who has permission on the current database.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "is_success": true,
  "message": "",
  "object_name": "9561",
  "object_type": "flink",
  "privileges": [
    {
      "is_admin": true,
      "privileges": [
        "ALL"
      ],
      "user_name": "ei_dlics_d00352431"
    },
    {
      "is_admin": false,
      "privileges": [
        "GET"
      ],
      "user_name": "user1"
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DLI.0001",
  "error_msg": "user input validation failed, object_type sql or spark is not supported now"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
