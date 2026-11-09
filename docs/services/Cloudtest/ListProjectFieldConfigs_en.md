# ListProjectFieldConfigs

Query project field configuration

- Service: Cloudtest (Cloudtest)
- API Version: v1
- Request: `GET /GT3KServer/v4/projects/{{project_id}}/field-configs`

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
hcloud Cloudtest ListProjectFieldConfigs --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  status
    string    success|error
  result.total
    integer    If the number of start records is greater than the actual total number of records, the value is 0. This parameter is available only for pagination requests.
  result.value.[N].uri
    string    Field Configuration URI ID
  result.value.[N].updator.id
    string    ID
  result.value.[N].updator.name
    string    Name
  result.value.[N].description
    string    Description
  result.value.[N].customName
    string    Project cases custom field name
  result.value.[N].table_field_name
    string    Field name (corresponding to the backend parameter name
  result.value.[N].value_type
    string    value type (text、textArea、radio、checkbox、date、number、user)。
  result.value.[N].value_type_name
    string    Field Type Internationalization Name
  result.value.[N].is_system
    integer    Indicates whether the field is system.
  result.value.[N].is_display
    integer    Whether to display
  result.value.[N].is_required
    integer    Mandatory or Not
  result.value.[N].sort_numb
    integer    Sequential Value
  result.value.[N].default_value
    string    Default value
  result.value.[N].custom_field_uri
    string    Extended field URI (used for querying extended fields in linked tables)
  result.value.[N].resource_type
    string    Resource Typ
  result.value.[N].creator.id
    string    ID
  result.value.[N].creator.name
    string    Name
  result.value.[N].create_time_stamp
    integer    Create Timestamp
  result.value.[N].update_time_stamp
    integer    Update Timestamp
  result.value.[N].project_uuid
    string    Project UUID
  result.value.[N].option_vos.[N].uri
    string    Field option URI identifier. This parameter is not transferred when you add data. It is mandatory when you modify or delete data.
  result.value.[N].option_vos.[N].name
    string    Option Name
  result.value.[N].option_vos.[N].code
    string    Value of the optional
  result.value.[N].option_vos.[N].updator.id
    string    ID
  result.value.[N].option_vos.[N].updator.name
    string    Name
  result.value.[N].option_vos.[N].description
    string    Description
  result.value.[N].option_vos.[N].flag
    integer    Modification flag
  result.value.[N].option_vos.[N].sort_numb
    integer    Sort Number
  result.value.[N].option_vos.[N].creator.id
    string    ID
  result.value.[N].option_vos.[N].creator.name
    string    Name
  result.value.[N].option_vos.[N].create_time_stamp
    integer    Create Timestamp
  result.value.[N].option_vos.[N].update_time_stamp
    integer    Update Timestamp
  result.value.[N].custom_field_id
    integer    Project cases custom field id（1-25）
  result.value.[N].custom_field_name
    string    Project cases custom field name
  result.value.[N].custom_field_param
    string    Project cases custom field param
  result.reason
    string    Content of a service failure message. This parameter is available only for internal interfaces.
  result.page_size
    integer    -
  result.page_no
    integer    -
  result.has_more
    boolean    -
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
    "has_more": true,
    "page_no": 0,
    "page_size": 0,
    "reason": "string",
    "total": 0,
    "value": [
      {
        "create_time_stamp": 1660617231016,
        "creator": {
          "id": "id",
          "name": "name"
        },
        "customName": "Name aaa",
        "custom_field_id": 1,
        "custom_field_name": "Project cases custom field name",
        "custom_field_param": "custom_field_1",
        "custom_field_uri": "fdsj58mnfgb524",
        "default_value": "Value 1",
        "description": "Description",
        "is_display": 1,
        "is_required": 1,
        "is_system": 1,
        "option_vos": [
          {
            "code": "1",
            "create_time_stamp": 1660617231016,
            "creator": {
              "id": "id",
              "name": "name"
            },
            "description": "Description",
            "flag": 0,
            "name": "test method 1",
            "sort_numb": 10,
            "update_time_stamp": 1660617231016,
            "updator": {
              "id": "id",
              "name": "name"
            },
            "uri": "005t3o8pmtm"
          }
        ],
        "project_uuid": "1f22e3511dd348e38131b4066afbd0b4",
        "resource_type": "TestCase",
        "sort_numb": 10,
        "table_field_name": "status,name,result",
        "update_time_stamp": 1660617231016,
        "updator": {
          "id": "id",
          "name": "name"
        },
        "uri": "005t3o8pmtm",
        "value_type": "text",
        "value_type_name": "checkbox"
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
