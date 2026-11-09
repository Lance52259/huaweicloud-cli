# ListTag

This API is used to query resources using tags.

- Service: DNS (DNS)
- API Version: v2
- Request: `POST /v2/{{project_id}}/{{resource_type}}/resource_instances/action`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --resource_type
    required    string    path    **Definition**
    Resource type.
    **Constraints**
    N/A
    **Range**
    - DNS-public_zone: Public zone
    - DNS-private_zone: Private zone
    - DNS-public_recordset: Record set of a public zone
    - DNS-private_recordset: Record set of a private zone
    - DNS-ptr_record: PTR record
    
    **Default Value**
    N/A
  --action
    required    string    body    Operation to be performed. The value options are case sensitive.
    
    Value options: 
    
    - **filter**: Resources are queried in pages by filter condition.
    - **count**: The total number of resources is queried.
  --limit
    optional    integer    body    The number of records returned on each page during pagination query. Range: **1** to **1000**. If **action** is set to **filter**, the default value is **1000**. If **action** is set to **count**, this parameter is not required.
  --matches.[N].key
    optional    string    body    Tag key. The current value is **resource_name**.
  --matches.[N].value
    optional    string    body    Value. It can contain a maximum of 255 Unicode characters.
  --not_tags.[N].key
    optional    string    body    Key. It can contain a maximum of 128 Unicode characters. The tag key cannot be left blank. (This parameter is not verified in the search process.)
  --not_tags.[N].values.[N]
    optional    array<string>    body    Value list. Each value can contain a maximum of 255 Unicode characters. An asterisk (&ast;) is a reserved character. If the value starts with an asterisk, fuzzy matching will work for the string following the asterisk. If this parameter is not specified, any value is matched. All values are in the OR relationship.
  --not_tags_any.[N].key
    optional    string    body    Key. It can contain a maximum of 128 Unicode characters. The tag key cannot be left blank. (This parameter is not verified in the search process.)
  --not_tags_any.[N].values.[N]
    optional    array<string>    body    Value list. Each value can contain a maximum of 255 Unicode characters. An asterisk (&ast;) is a reserved character. If the value starts with an asterisk, fuzzy matching will work for the string following the asterisk. If this parameter is not specified, any value is matched. All values are in the OR relationship.
  --offset
    optional    integer    body    Start offset of the pagination query. The query will start from the next resource of the offset value. The value ranges from **0** to **2147483647**, and the default value is **0**. This parameter is not required when data on the first page is queried. When you query resources on subsequent pages, set the value of **offset** to the location returned in the response body for the previous query. If **action** is set to **filter**, the default value is **0**. The value must be a number and cannot be a negative number. If **action** is set to **count**, this parameter does not exist.
  --tags.[N].key
    optional    string    body    Key. It can contain a maximum of 128 Unicode characters. The tag key cannot be left blank. (This parameter is not verified in the search process.)
  --tags.[N].values.[N]
    optional    array<string>    body    Value list. Each value can contain a maximum of 255 Unicode characters. An asterisk (&ast;) is a reserved character. If the value starts with an asterisk, fuzzy matching will work for the string following the asterisk. If this parameter is not specified, any value is matched. All values are in the OR relationship.
  --tags_any.[N].key
    optional    string    body    Key. It can contain a maximum of 128 Unicode characters. The tag key cannot be left blank. (This parameter is not verified in the search process.)
  --tags_any.[N].values.[N]
    optional    array<string>    body    Value list. Each value can contain a maximum of 255 Unicode characters. An asterisk (&ast;) is a reserved character. If the value starts with an asterisk, fuzzy matching will work for the string following the asterisk. If this parameter is not specified, any value is matched. All values are in the OR relationship.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DNS ListTag --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DNS ListTag --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "action": "string",
    "limit": 0,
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
    "offset": 0,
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
hcloud DNS ListTag --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  resources.[N].resource_id
    string    Resource ID.
  resources.[N].resource_detail
    object    Resource details. This field is reserved, and its value defaults to an empty string.
  resources.[N].tags.[N].key
    string    **Definition**
    The tag key.
    **Range**
    - Cannot be left blank.
    - Must be unique for each resource.
    - Contains up to 128 characters.
    - Cannot start or end with a space, or start with **_sys_**. Only letters, digits, spaces, and the following special characters are allowed: _.:=+-@
  resources.[N].tags.[N].value
    string    **Definition**
    The tag value.
    **Range**
    - Can be left blank.
    - Can contain a maximum of 255 characters.
    - Only letters, digits, spaces, and the following special characters are allowed: _.:/=+-@
  resources.[N].resource_name
    string    Resource name. If no resource name is matched, this parameter is left blank.
  total_count
    integer    List of tags added to a resource.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "resources": [
    {
      "resource_detail": null,
      "resource_id": "cdfs_cefs_wesas_12_dsad",
      "resource_name": "resource1",
      "tags": [
        {
          "key": "key1",
          "value": "value1"
        },
        {
          "key": "key2",
          "value": "value1"
        }
      ]
    }
  ],
  "total_count": 1000
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
