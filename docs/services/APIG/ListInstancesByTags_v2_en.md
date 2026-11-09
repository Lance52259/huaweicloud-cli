# ListInstancesByTags

This API is used to query gateways by tag.

- Service: APIG (APIG)
- API Version: v2
- Request: `POST /v2/{{project_id}}/apigw/resource-instances/filter`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    optional    integer    query    Number of items displayed on each page. A value less than or equal to 0 will be automatically converted to 20, and a value greater than 500 will be automatically converted to 500.
  --offset
    optional    integer    query    Offset from which the query starts. If the value is less than 0, it is automatically converted to 0.
  --matches.[N].key
    optional    string    body    Specifies the field to be matched.
    - resource_name indicates that the APIG instance name is used for matching.
  --matches.[N].value
    optional    string    body    Indicates the value. 
    The value can contain UTF-8 letters, digits, spaces, and the following characters: (_.:/=+-@) : / = + - @
  --sys_tags.[N].key
    optional    string    body    Key.
    
    Include UTF-8 letters, digits, spaces, or special characters (_.:=+-@).
    
    Do not start with \_sys\_ because it is a system label.
  --sys_tags.[N].values.[N]
    optional    array<string>    body    Value.
              
    You can enter letters, digits, and spaces or other special characters (_.:/=+-@) in UTF-8 format.
  --tags.[N].key
    optional    string    body    Key.
    
    Include UTF-8 letters, digits, spaces, or special characters (_.:=+-@).
    
    Do not start with \_sys\_ because it is a system label.
  --tags.[N].values.[N]
    optional    array<string>    body    Value.
              
    You can enter letters, digits, and spaces or other special characters (_.:/=+-@) in UTF-8 format.
  --without_any_tag
    optional    boolean    body    Resources to be queried contain no tags. If this parameter is set to **true**, all resources without tags are queried. In this case, the **tags** field is ignored. 
    If this parameter is set to **false** or not specified, it does not take effect.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud APIG ListInstancesByTags/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud APIG ListInstancesByTags/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "matches": [
      {
        "key": "resource_name",
        "value": "apig-test"
      }
    ],
    "sys_tags": [
      {
        "key": "string",
        "values": [
          {}
        ]
      }
    ],
    "tags": [
      {
        "key": "string",
        "values": [
          {}
        ]
      }
    ],
    "without_any_tag": false
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud APIG ListInstancesByTags/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  resources.[N].resouce_detail
    string    Detailed description of the gateway. Not supported.
  resources.[N].resource_id
    string    Gateway ID.
  resources.[N].resource_name
    string    Gateway name.
  resources.[N].tags.[N].key
    string    Key.
    
    Include UTF-8 letters, digits, spaces, or special characters (_.:=+-@).
    
    Do not start with \_sys\_ because it is a system label.
  resources.[N].tags.[N].value
    string    Value.
    
    You can enter letters, digits, and spaces or other special characters (_.:/=+-@) in UTF-8 format.
  total_count
    integer    Total number of records.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "resources": [
    {
      "resouce_detail": null,
      "resource_id": "e120108ac331422cb539d8609e9a7bb2",
      "resource_name": "apig_instance",
      "tags": [
        {
          "key": "test-key",
          "value": "test-value"
        }
      ]
    }
  ],
  "total_count": 1
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "APIC.7102",
  "error_msg": "Incorrect token or token resolution failed"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "APIC.7106",
  "error_msg": "No permissions to request for the method"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "APIC.9000"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
