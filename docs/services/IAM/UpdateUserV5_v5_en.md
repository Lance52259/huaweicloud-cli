# UpdateUserV5

This API is used to modify an IAM user.

- Service: IAM (IAM)
- API Version: v5
- Request: `PUT /v5/users/{{user_id}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --user_id
    required    string    path    IAM user ID.
  --enabled
    optional    boolean    body    Indicates whether an IAM user is enabled.
  --new_description
    optional    string    body    IAM user description. The value can contain 0 to 255 characters and cannot contain the following special characters: @, #, %, &, <, >, \\, $, ^, and *.
  --new_user_name
    optional    string    body    IAM username. The value contains 1 to 64 characters, including only letters, digits, underscores (_), hyphens (-), periods (.), and spaces, and cannot start with a digit.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud IAM UpdateUserV5/v5 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IAM UpdateUserV5/v5 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "enabled": true,
    "new_description": "string",
    "new_user_name": "string"
  },
  "path": {
    "user_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud IAM UpdateUserV5/v5 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  user.description
    string    IAM user description. The value can contain 0 to 255 characters and cannot contain the following special characters: @, #, %, &, <, >, \\, $, ^, and *.
  user.user_name
    string    IAM username. The value contains 1 to 64 characters, including only letters, digits, underscores (_), hyphens (-), periods (.), and spaces, and cannot start with a digit.
  user.is_root_user
    boolean    Indicates whether an IAM user is a root user.
  user.created_at
    string    Time when an IAM user was created.
  user.user_id
    string    IAM user ID.
  user.urn
    string    Uniform resource name.
  user.enabled
    boolean    Indicates whether an IAM user is enabled.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "user": {
    "created_at": "2023-04-26T03:49:42Z",
    "description": "description",
    "enabled": true,
    "is_root_user": false,
    "urn": "iam::accountid:user:name",
    "user_id": "string",
    "user_name": "name"
  }
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```
### Error response example (HTTP 403)

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```
### Error response example (HTTP 409)

```json
{
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
