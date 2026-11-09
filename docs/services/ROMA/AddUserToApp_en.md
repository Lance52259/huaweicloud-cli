# AddUserToApp

- This API is used to set members of an application. If an empty array is carried, the existing members are cleared.
 - The setting is a full update, rather than an incremental update. In other words, the members of the application are replaced with the members carried In the request.


- Service: ROMA (ROMA)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/instances/{{instance_id}}/apps/{{app_id}}/users`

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
  --users.[N].id
    optional    string    body    User ID.
  --users.[N].roles.[N]
    optional    array<string>    body    Application permissions.
     - **read**: permission to read resources of an application, including API debugging. This permission must be included.
     - **access**: permission to access resources of an application.
     - **delete**: permission to delete resources of an application.
     - **modify**: permission to modify resources of an application, including API release and removal.
     - **admin**: all permissions on an application and its resources.
     - When only the user **admin** is provided, all other permissions are automatically applied.
     - The **read** permission is automatically applied when it is not provided.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ROMA AddUserToApp --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ROMA AddUserToApp --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "users": [
      {
        "id": "string",
        "roles": [
          {}
        ]
      }
    ]
  },
  "path": {
    "app_id": "value",
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ROMA AddUserToApp --cli-profile=profileName --cli-jsonInput=request.json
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
