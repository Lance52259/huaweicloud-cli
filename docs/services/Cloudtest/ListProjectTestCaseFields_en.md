# ListProjectTestCaseFields

Obtain the list of customized fields of project test cases.

- Service: Cloudtest (Cloudtest)
- API Version: v1
- Request: `GET /GT3KServer/v4/{{project_id}}/testcase/field/batch-query`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
```

## Examples

```bash
hcloud Cloudtest ListProjectTestCaseFields --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  status
    string    External, success|error; internal, ok|failed
  result.value.[N].uri
    string    Project cases custom field primary key
  result.value.[N].name
    string    Project cases custom field name
  result.value.[N].type
    string    Project cases custom field type（text、textArea、radio、checkBox、date、number、single selected user）
  result.value.[N].options
    string    Project cases custom field option（For the numeric type, the array has two values. The first value is the minimum value, and the second value is the maximum value.）
  result.value.[N].description
    string    Project cases custom field description
  result.value.[N].creator
    string    Project cases custom field creator
  result.value.[N].updater
    string    Project cases custom field updater
  result.value.[N].custom_field_id
    integer    Project cases custom field id（1-25）
  result.value.[N].custom_field_name
    string    Project cases custom field name
  result.value.[N].custom_field_param
    string    Project cases custom field param
  result.value.[N].type_name
    string    Project cases custom field type name
  result.value.[N].create_time
    string    Project cases custom field create time
  result.value.[N].create_time_timestamp
    integer    Project cases custom field create time timestamp
  result.value.[N].update_time
    string    Project cases custom field update time
  result.value.[N].update_time_timestamp
    integer    Project cases custom field update time timestamp
  result.value.[N].project_uuid
    string    project id
  error.code
    string    Error code of a service failure.
  error.reason
    string    Business failure message
  request_id
    string    The value is transferred by the interface invoking party. You are advised to use the UUID to ensure the uniqueness of the request.
  server_address
    string    This attribute is available only for internal interfaces.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "error": {
    "code": "string",
    "reason": "string"
  },
  "request_id": "string",
  "result": {
    "value": [
      {
        "create_time": "string",
        "create_time_timestamp": 1660617231016,
        "creator": "efdb403066474ab08836b9eeaaa23bca",
        "custom_field_id": 1,
        "custom_field_name": "Project cases custom field name",
        "custom_field_param": "custom_field_1",
        "description": "Descriptionaaa",
        "name": "aaa",
        "options": "[\"option aaa\",\"option bbb\"]",
        "project_uuid": "2092b90c0ba54bbf82c45d1c8e44c078",
        "type": "text",
        "type_name": "test item",
        "update_time": "string",
        "update_time_timestamp": 1660617231016,
        "updater": "efdb403066474ab08836b9eeaaa23bca",
        "uri": "v90p0000ui3lus3l"
      }
    ]
  },
  "server_address": "string",
  "status": "string"
}
```
### Error response example (HTTP 400)

```json
{
  "code": "string",
  "reason": "string"
}
```
### Error response example (HTTP 401)

```json
{
  "code": "string",
  "reason": "string"
}
```
### Error response example (HTTP 404)

```json
{
  "code": "string",
  "reason": "string"
}
```
### Error response example (HTTP 500)

```json
{
  "code": "string",
  "reason": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
