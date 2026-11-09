# RunAuthorizationAction

This API is used to grant, revoke, or update DLI resource permissions granted to users or projects.

- Service: DLI (DLI)
- API Version: v1
- Request: `PUT /v1.0/{{project_id}}/authorization`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --action
    required    string    body    Whether to grant or revoke the permission. The value can be **grant**, **revoke**, or **update**.
    A user can perform update operations only when the user has both the **grant** and **revoke** permissions.
  --privileges.[N].object
    required    string    body    Resource-specific permissions. For details, see https://support.huaweicloud.com/intl/en-us/usermanual-dli/dli_01_0417.html.
  --privileges.[N].privileges.[N]
    required    array<string>    body    List of permissions to be granted, revoked, or updated.
    Notes:
    If **action** is **update** and the update list is empty, all DLI resource permissions of the user will be revoked.
  --projectId
    optional    string    body    The project ID that has been authorized. After data is authorized to other projects, the administrator of that project will have access to the specified database or data table.
  --user_name
    optional    string    body    Name of the user who is assigned the permissions. The user will have the permission to access the specified DLI resources, and revoke or update the access permission.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DLI RunAuthorizationAction --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DLI RunAuthorizationAction --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "action": "grant",
    "privileges": [
      {
        "object": "string",
        "privileges": [
          {}
        ]
      }
    ],
    "projectId": "string",
    "user_name": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DLI RunAuthorizationAction --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  is_success
    boolean    Whether the request is executed. Value true indicates that the request is successfully executed.
  message
    string    System prompt. If execution succeeds, the message may be left blank.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "is_success": true,
  "message": "string"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
