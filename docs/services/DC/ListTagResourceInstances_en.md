# ListTagResourceInstances

This API is used to query resources such as virtual gateways and virtual interfaces by tag.

- Service: DC (DC)
- API Version: v3
- Request: `POST /v3/{{project_id}}/{{resource_type}}/resource-instances/action`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --resource_type
    required    string    path    Specifies the Direct Connect resource type.
    
    - **dc-directconnect**: connection
    - **dc-vgw**: virtual gateway
    - **dc-vif**: virtual interface
  --action
    required    string    body    Specifies the operation to perform, which can be **filter** or **count**.
    
    **filter** indicates pagination query. **count** indicates that the total number of results meeting the search criteria will be returned. Returning other fields is not allowed.
  --limit
    optional    string    body    Specifies the number of records to be queried. This parameter is not available when **action** is set to **count**. If **action** is set to **filter**, the default value is **1000**. The maximum value is **1000**, and the minimum value is **1**. The value cannot be a negative number.
  --matches.[N].key
    optional    string    body    Specifies the tag key. The value can be **dc-directconnect**, **dc-vgw**, or **dc-vif**.
  --matches.[N].value
    optional    string    body    Specifies the tag value. Each value can contain a maximum of 255 Unicode characters.
  --not_tags.[N].key
    optional    string    body    Specifies the tag key. Each tag key can contain a maximum of 127 Unicode characters. **key** must be specified.
  --not_tags.[N].values.[N]
    optional    array<string>    body    Specifies the list of tag values. Each value can contain a maximum of 255 Unicode characters.
  --not_tags_any.[N].key
    optional    string    body    Specifies the tag key. Each tag key can contain a maximum of 127 Unicode characters. **key** must be specified.
  --not_tags_any.[N].values.[N]
    optional    array<string>    body    Specifies the list of tag values. Each value can contain a maximum of 255 Unicode characters.
  --offset
    optional    string    body    Specifies the index position. The query starts from the next data record indexed by this parameter. You do not need to specify this parameter when you query resources on the first page. When you query resources on subsequent pages, set this parameter to the value returned in the response body for the previous query. This parameter is not available when **action** is set to **count**. If **action** is set to **filter**, the value must be a number, and the default value is **0**. The value cannot be a negative number.
  --sys_tags.[N].key
    optional    string    body    Specifies the tag key. Each tag key can contain a maximum of 127 Unicode characters. **key** must be specified.
  --sys_tags.[N].values.[N]
    optional    array<string>    body    Specifies the list of tag values. Each value can contain a maximum of 255 Unicode characters.
  --tags.[N].key
    optional    string    body    Specifies the tag key. Each tag key can contain a maximum of 127 Unicode characters. **key** must be specified.
  --tags.[N].values.[N]
    optional    array<string>    body    Specifies the list of tag values. Each value can contain a maximum of 255 Unicode characters.
  --tags_any.[N].key
    optional    string    body    Specifies the tag key. Each tag key can contain a maximum of 127 Unicode characters. **key** must be specified.
  --tags_any.[N].values.[N]
    optional    array<string>    body    Specifies the list of tag values. Each value can contain a maximum of 255 Unicode characters.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DC ListTagResourceInstances --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DC ListTagResourceInstances --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "action": "filter",
    "limit": "string",
    "matches": [
      {
        "key": "string",
        "value": "string"
      }
    ],
    "not_tags": [
      {
        "key": "string",
        "values": [
          {}
        ]
      }
    ],
    "not_tags_any": [
      {
        "key": "string",
        "values": [
          {}
        ]
      }
    ],
    "offset": "string",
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
    "tags_any": [
      {
        "key": "string",
        "values": [
          {}
        ]
      }
    ]
  },
  "path": {
    "project_id": "value",
    "resource_type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DC ListTagResourceInstances --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  resources.[N].resource_detail
    object    Specifies the resource details.
  resources.[N].resource_id
    string    Specifies the resource ID.
  resources.[N].resource_name
    string    Specifies the resource name. This parameter is an empty string by default if there is no resource name.
  resources.[N].tags.[N].key
    string    Specifies the tag key. Each key cannot start or end with a space, or start with _sys_. Only letters, digits, spaces, and the following special characters are allowed: _.:=+-@
  resources.[N].tags.[N].value
    string    Specifies the tag value. The value can contain letters, digits, spaces, and the following special characters: _.:/=+-@
  resources.[N].sys_tags.[N].key
    string    Specifies the tag key. Each key cannot start or end with a space, or start with _sys_. Only letters, digits, spaces, and the following special characters are allowed: _.:=+-@
  resources.[N].sys_tags.[N].value
    string    Specifies the tag value. The value can contain letters, digits, spaces, and the following special characters: _.:/=+-@
  total_count
    integer    Specifies the total number of records.
  request_id
    string    Specifies the request ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "request_id": "9a4f4dfc4fb2fc101e65bba07d908535",
  "resources": [],
  "total_count": 0
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
