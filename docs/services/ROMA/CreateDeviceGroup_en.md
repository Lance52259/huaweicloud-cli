# CreateDeviceGroup

This API is used to create a device group.

- Service: ROMA (ROMA)
- API Version: v2
- Request: `POST /v2/{{project_id}}/link/instances/{{instance_id}}/device-groups`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
  --app_id
    required    string    body    ID of the application to which the group belongs.
  --name
    required    string    body    Group name, which is a string of 2 to 64 characters containing case-sensitive letters, digits, underscores (_), and hyphens (-).
  --parent_id
    required    integer    body    Parent group ID. The value is automatically rounded down.
  --description
    optional    string    body    Group description.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ROMA CreateDeviceGroup --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ROMA CreateDeviceGroup --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "app_id": "string",
    "description": "string",
    "name": "string",
    "parent_id": 0
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ROMA CreateDeviceGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  app_id
    string    ID of the application to which the group belongs.
  app_name
    string    Application name.
  created_datetime
    string    Time when the group was created.
  created_user.user_id
    string    User ID (reserved).
  created_user.user_name
    string    Username.
  description
    string    Group description, which contains a maximum of 200 characters.
  id
    integer    Group ID
  last_updated_datetime
    string    Last modification time.
  last_updated_user.user_id
    string    User ID (reserved).
  last_updated_user.user_name
    string    Username.
  name
    string    Group name, which is a string of 2 to 64 characters containing letters, digits, underscores (_), and hyphens (-).
  parent_id
    integer    Parent group ID.
  permissions.[N]
    array<string>    Permission.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "app_id": "fe382523-cf76-4152-9fc6-f772d4427302",
  "app_name": "app-link",
  "created_datetime": "2020-12-11",
  "created_user": {
    "user_id": "6546435432432",
    "user_name": "user1"
  },
  "description": "group",
  "id": 1,
  "last_updated_datetime": "2020-12-11",
  "last_updated_user": {
    "user_id": "6546435432432",
    "user_name": "user1"
  },
  "name": "group1",
  "parent_id": 0,
  "permissions": [
    "read",
    "access",
    "delete",
    "modify"
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "SCB.00000000",
  "error_msg": "Parameter is not valid for operation [romalink.link-device-groups.save]. Parameter is [request]. Processor is [body].",
  "requestId": "4946aac3-6f8f-46b8-8b06-513f4084196c-1619602488278-cnnorth7a-P-romalink-service01"
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "ROMA.00110006",
  "error_msg": "The resource does not exist. Check whether the resource ID 1 is correct.",
  "requestId": "624c8be1-39b6-47b7-941d-c159aced368a-1619602544650-cnnorth7a-P-romalink-service01"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "ROMA.00110002",
  "error_msg": "The instance does not exist. project_id: 397cd10b30544c588b2f4a56d83856c4, instance_id: f3bb386a-23ec-47aa-9943-4c60ac658611",
  "request_id": "c8c06d0a-be92-4fdf-9d10-bc20131ab158-1619593104919-cnnorth7a-P-romalink-service01"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
