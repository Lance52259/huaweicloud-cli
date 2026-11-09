# CreateRomaApp

This API is used to create an application.

- Service: ROMA (ROMA)
- API Version: v2
- Request: `POST /v2/{{project_id}}/instances/{{instance_id}}/apps`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
  --name
    required    string    body    Application name.
     - Characters allowed: letters, digits, hyphens (-), underscores (_), periods (.), spaces, and parentheses.
     - Constraints: The value must be unique in an instance.
  --favorite
    optional    boolean    body    Whether to favorite the application. Favorited applications will be displayed preferentially in the list.
  --key
    optional    string    body    Application authentication access key. If no key is specified, a random value is generated.
     - Characters allowed: letters, digits, hyphens (-), underscores (_), at signs (@), and periods (.); The value must start with a letter or digit.
     - Constraints: The value must be unique in an instance.
  --remark
    optional    string    body    Application description.
  --secret
    optional    string    body    Application authentication access secret. If this field does not exist or the value is null, a random value is generated.
     - Characters allowed: letters, digits, and the following special characters: ! @#$%+=.-/
     - Complexity: a combination of uppercase letters, lowercase letters, digits, and special characters. Complexity check is not required.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ROMA CreateRomaApp --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ROMA CreateRomaApp --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "favorite": true,
    "key": "TEI95R8RZ2pIf8UM",
    "name": "AppName",
    "remark": "example",
    "secret": "JNs1VK3vLdTT9Djd"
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
hcloud ROMA CreateRomaApp --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  create_time
    string    Creation time.
  created_user.user_id
    string    ID of the user who created the application.
  created_user.user_name
    string    Name of the user who created the application.
  favorite
    boolean    Whether to favorite the application. Favorited applications will be displayed preferentially in the list.
  id
    string    Application ID.
  key
    string    Application authentication access key. If no key is specified, a random value is generated.
     - Characters allowed: letters, digits, hyphens (-), underscores (_), at signs (@), and periods (.); The value must start with a letter or digit.
     - Constraints: The value must be unique in an instance.
  last_updated_user.user_id
    string    ID of the user who last updated the application.
  last_updated_user.user_name
    string    Name of the user who last updated the application.
  name
    string    Application name.
     - Characters allowed: letters, digits, hyphens (-), underscores (_), periods (.), spaces, and parentheses.
     - Constraints: The value must be unique in an instance.
  owner
    boolean    Whether the user is the owner of the application.
  remark
    string    Application description.
  roles.[N]
    array<string>    Application permissions.
     - **read**: permission to read resources of an application, including API debugging. This permission must be included.
     - **access**: permission to access resources of an application.
     - **delete**: permission to delete resources of an application.
     - **modify**: permission to modify resources of an application, including API release and removal.
     - **admin**: all permissions on an application and its resources.
     - When only the user **admin** is provided, all other permissions are automatically applied.
     - The **read** permission is automatically applied when it is not provided.
  update_time
    string    Update time.
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "create_time": "2019-12-06T06:49:04.000Z",
  "created_user": {
    "user_id": "string",
    "user_name": "string"
  },
  "favorite": true,
  "id": "b2e6b145-4f3f-4a80-aa45-f4b8029f95a3",
  "key": "TEI95R8RZ2pIf8UM",
  "last_updated_user": {
    "user_id": "string",
    "user_name": "string"
  },
  "name": "AppName",
  "owner": true,
  "remark": "example",
  "roles": [
    "read, access, delete, modify, admin"
  ],
  "update_time": "2019-12-06T06:49:04.000Z"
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
