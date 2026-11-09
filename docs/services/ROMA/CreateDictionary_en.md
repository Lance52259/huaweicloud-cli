# CreateDictionary

This API is used to create a dictionary.

- Service: ROMA (ROMA)
- API Version: v2
- Request: `POST /v2/{{project_id}}/instances/{{instance_id}}/dictionaries`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
  --code
    required    string    body    Dictionary code.
     - Characters allowed: letters, digits, underscores (_), and spaces
     - Constraints: The value must be unique in an instance.
  --name
    required    string    body    Dictionary name.
     - Characters allowed: letters, digits, underscores (_), and spaces
     - Constraints: The value must be unique in an instance.
  --extend_one
    optional    string    body    Extended field 1.
     - Characters allowed: letters, digits, underscores (_), and spaces
  --extend_two
    optional    string    body    Extended field 2.
     - Characters allowed: letters, digits, underscores (_), and spaces
  --order
    optional    integer    body    Dictionary order. A smaller value indicates a higher order.
  --parent_code
    optional    string    body    Parent dictionary code. If the value is null, the dictionary is a top-level dictionary.
  --remark
    optional    string    body    Dictionary description.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ROMA CreateDictionary --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ROMA CreateDictionary --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "code": "string",
    "extend_one": "string",
    "extend_two": "string",
    "name": "string",
    "order": 0,
    "parent_code": "string",
    "remark": "string"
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
hcloud ROMA CreateDictionary --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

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

### Successful response example (HTTP 201)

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
