# CheckAuthUsersOfApp

This API is used to query members of an application.

- Service: ROMA (ROMA)
- API Version: v2
- Request: `GET /v2/{{project_id}}/instances/{{instance_id}}/apps/{{app_id}}/users`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --app_id
    required    string    path    Application ID.
  --instance_id
    required    string    path    Instance ID.
  --user_name
    optional    string    query    Name of the member to query. Exact match is used.
```

## Examples

```bash
hcloud ROMA CheckAuthUsersOfApp --cli-profile=profileName --project_id=value --app_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    Application ID.
  total
    integer    Total number of members of an application.
  users.[N].id
    string    User ID.
  users.[N].name
    string    Username.
  users.[N].roles.[N]
    array<string>    Application permissions.
     - **read**: permission to read resources of an application, including API debugging. This permission must be included.
     - **access**: permission to access resources of an application.
     - **delete**: permission to delete resources of an application.
     - **modify**: permission to modify resources of an application, including API release and removal.
     - **admin**: all permissions on an application and its resources.
     - When only the user **admin** is provided, all other permissions are automatically applied.
     - The **read** permission is automatically applied when it is not provided.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "id": "b2e6b145-4f3f-4a80-aa45-f4b8029f95a3",
  "total": 1,
  "users": [
    {
      "id": "string",
      "name": "string",
      "roles": [
        "read, access, delete, modify, admin"
      ]
    }
  ]
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "ROMA.00000101",
  "error_details": "some error details here",
  "error_msg": "error summary",
  "request_id": "13760c1fe8655e61209b75665e9bef43"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
