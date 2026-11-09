# ShowInstancesNumByTags

This API is used to query the number of gateways with a specified tag.

- Service: APIG (APIG)
- API Version: v2
- Request: `POST /v2/{{project_id}}/apigw/resource-instances/count`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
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

Run `hcloud APIG ShowInstancesNumByTags/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud APIG ShowInstancesNumByTags/v2 --skeleton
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
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud APIG ShowInstancesNumByTags/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_count
    integer    Total number of records.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "total_count": 20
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
