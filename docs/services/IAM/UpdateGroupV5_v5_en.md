# UpdateGroupV5

This API is used to modify a group.

- Service: IAM (IAM)
- API Version: v5
- Request: `PUT /v5/groups/{{group_id}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --group_id
    required    string    path    Group ID. The value contains 1 to 64 characters, including only letters, digits, and hyphens (-).
  --new_group_description
    optional    string    body    User group description. The value can contain 0 to 255 characters and cannot contain the following special characters: @, #, %, &, <, >, \\, $, ^, and *.
  --new_group_name
    optional    string    body    User group name. The value can contain 1 to 128 characters, including letters, digits, spaces, underscores (_), hyphens (-), and braces ({ and }).
```

## Examples

```bash
hcloud IAM UpdateGroupV5/v5 --cli-profile=profileName --group_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  group.group_id
    string    Group ID.
  group.group_name
    string    User group name. The value can contain 1 to 128 characters, including letters, digits, spaces, underscores (_), hyphens (-), and braces ({ and }).
  group.created_at
    string    Time when a group was created.
  group.urn
    string    Uniform resource name.
  group.description
    string    User group description. The value can contain 0 to 255 characters and cannot contain the following special characters: @, #, %, &, <, >, \\, $, ^, and *.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "group": {
    "created_at": "2023-09-11T10:13:25.414Z",
    "description": "description",
    "group_id": "string",
    "group_name": "name",
    "urn": "iam::accountid:group:name"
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
