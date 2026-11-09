# ListRomaApp

This API is used to query applications that meet all the given conditions.

- Service: ROMA (ROMA)
- API Version: v2
- Request: `GET /v2/{{project_id}}/instances/{{instance_id}}/apps`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
  --auth_role
    optional    string    query    Permissions of applications to query.
  --favorite
    optional    boolean    query    Query scope related to favorited applications.
     - If this parameter is not specified, all applications on which the caller has permissions are queried.
     - If this parameter is set to **true**, favorited applications are queried.
     - If this parameter is set to **false**, unfavorited applications are queried.
  --limit
    optional    integer    query    Number of items displayed on each page.
  --name
    optional    string    query    Application name. Fuzzy match by application name is supported.
  --offset
    optional    integer    query    Offset, which is greater than or equal to **0**.
  --owner
    optional    boolean    query    Query scope related to accessible applications.
     - If this parameter is not specified, all applications on which the caller has permissions are queried.
     - If this parameter is set to **true**, applications created by the caller are queried.
     - If this parameter is set to **false**, applications that are not created by the caller and on which the caller has permissions are queried, for example, applications shared by other users.
  --user_name
    optional    string    query    Name of the user who has permissions on applications to query. This parameter is used to filter out applications on which the specified user has permissions from all the applications on which the caller has permissions.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ROMA ListRomaApp --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ROMA ListRomaApp --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "auth_role": "value",
    "favorite": true,
    "limit": 1,
    "name": "value",
    "offset": 1,
    "owner": true,
    "user_name": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ROMA ListRomaApp --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  apps.[N].create_time
    string    Creation time.
  apps.[N].created_user.user_id
    string    ID of the user who created the application.
  apps.[N].created_user.user_name
    string    Name of the user who created the application.
  apps.[N].favorite
    boolean    Whether to favorite the application. Favorited applications will be displayed preferentially in the list.
  apps.[N].id
    string    Application ID.
  apps.[N].key
    string    Application authentication access key. If no key is specified, a random value is generated.
     - Characters allowed: letters, digits, hyphens (-), underscores (_), at signs (@), and periods (.); The value must start with a letter or digit.
     - Constraints: The value must be unique in an instance.
  apps.[N].last_updated_user.user_id
    string    ID of the user who last updated the application.
  apps.[N].last_updated_user.user_name
    string    Name of the user who last updated the application.
  apps.[N].name
    string    Application name.
     - Characters allowed: letters, digits, hyphens (-), underscores (_), periods (.), spaces, and parentheses.
     - Constraints: The value must be unique in an instance.
  apps.[N].owner
    boolean    Whether the user is the owner of the application.
  apps.[N].remark
    string    Application description.
  apps.[N].roles.[N]
    array<string>    Application permissions.
     - **read**: permission to read resources of an application, including API debugging. This permission must be included.
     - **access**: permission to access resources of an application.
     - **delete**: permission to delete resources of an application.
     - **modify**: permission to modify resources of an application, including API release and removal.
     - **admin**: all permissions on an application and its resources.
     - When only the user **admin** is provided, all other permissions are automatically applied.
     - The **read** permission is automatically applied when it is not provided.
  apps.[N].update_time
    string    Update time.
  size
    integer    Number of applications displayed on the current page.
  total
    integer    Total number of applications.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "apps": [
    {
      "id": "b2e6b145-4f3f-4a80-aa45-f4b8029f95a3",
      "name": "AppName",
      "remark": "example"
    }
  ],
  "create_time": "2019-12-06T06:49:04Z",
  "created_user": {
    "user_id": "string",
    "user_name": "string"
  },
  "favorite": true,
  "key": "TEI95R8RZ2pIf8UM",
  "last_updated_user": {
    "user_id": "string",
    "user_name": "string"
  },
  "owner": "true,",
  "roles": [
    "read, access, delete, modify, admin,"
  ],
  "size": "0,",
  "total": "0,",
  "update_time": "2019-12-06T06:49:04Z"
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
