# CheckDictionary

This API is used to query the details of a dictionary.

- Service: ROMA (ROMA)
- API Version: v2
- Request: `GET /v2/{{project_id}}/instances/{{instance_id}}/dictionaries/{{dict_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --dict_id
    required    string    path    Dictionary ID.
  --instance_id
    required    string    path    Instance ID.
```

## Examples

```bash
hcloud ROMA CheckDictionary --cli-profile=profileName --project_id=value --dict_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  code
    string    Dictionary code.
     - Characters allowed: letters, digits, underscores (_), and spaces
     - Constraints: The value must be unique in an instance.
  create_time
    string    Time when the dictionary was created.
  extend_one
    string    Extended field 1.
     - Characters allowed: letters, digits, underscores (_), and spaces
  extend_two
    string    Extended field 2.
     - Characters allowed: letters, digits, underscores (_), and spaces
  id
    string    Dictionary ID.
  name
    string    Dictionary name.
     - Characters allowed: letters, digits, underscores (_), and spaces
     - Constraints: The value must be unique in an instance.
  order
    integer    Dictionary order. A smaller value indicates a higher order.
  parent_code
    string    Parent dictionary code. If the value is null, the dictionary is a top-level dictionary.
  remark
    string    Dictionary description.
  type
    string    Dictionary type.
     - **system**: built-in dictionary of the system. It can be edited but cannot be deleted.
     - **user**: dictionary created by a user.
  update_time
    string    Time when the dictionary was updated.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "code": "string",
  "create_time": "2019-12-06T06:49:04Z",
  "extend_one": "string",
  "extend_two": "string",
  "id": "string",
  "name": "string",
  "order": 0,
  "parent_code": "string",
  "remark": "string",
  "type": "system",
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
