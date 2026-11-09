# ListResourceInstances

This API is used to query resources of a tenant by tag.

- Service: VPCEP (VPCEP)
- API Version: v1
- Request: `POST /v1/{{project_id}}/{{resource_type}}/resource_instances/action`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --resource_type
    required    string    path    Specifies the resource type. The type is endpoint_service or endpoint.
  --action
    required    string    body    Specifies the action, which only can be filter and count.
    If this parameter is set to filter, the query is performed based on the filter criteria.
    If the parameter is set to count, only the total number of resources need to be returned.
  --limit
    optional    string    body    Specifies the number of records to be queried. This parameter is unavailable when action is set to count. If action is set to filter, the default value is 1000.
    The maximum value of limit is 1000 and the minimum value is 1.
  --matches.[N].key
    optional    string    body    Indicates the tag key. Only resource_name for key is supported. Other key values will be available later.
  --matches.[N].value
    optional    string    body    Value. Each value can contain a maximum of 255 Unicode characters. The character set of value is not verified.
  --not_tags.[N].key
    optional    string    body    Specifies the tag key.
    It contains a maximum of 127 Unicode characters. A tag key cannot be left blank. (The character set of this parameter is not verified during the search.)
    The tag key cannot be left blank, empty strings, or spaces. Before you verify and use it, delete spaces at the beginning and end of the tag key.
  --not_tags.[N].values.[N]
    optional    array<string>    body    Specifies the tag values.
    Each tag value contains a maximum of 255 Unicode characters. Before you verify and use it, delete spaces at the beginning and end of the tag value.
    The tag value can be an empty array but cannot be left blank. If values is left blank, it indicates any_value (querying any value).
    Values are in the OR relationship. The system does not verify the character set of values when searching for resources, but only verifies the length.
  --not_tags_any.[N].key
    optional    string    body    Specifies the tag key.
    It contains a maximum of 127 Unicode characters. A tag key cannot be left blank. (The character set of this parameter is not verified during the search.)
    The tag key cannot be left blank, empty strings, or spaces. Before you verify and use it, delete spaces at the beginning and end of the tag key.
  --not_tags_any.[N].values.[N]
    optional    array<string>    body    Specifies the tag values.
    Each tag value contains a maximum of 255 Unicode characters. Before you verify and use it, delete spaces at the beginning and end of the tag value.
    The tag value can be an empty array but cannot be left blank. If values is left blank, it indicates any_value (querying any value).
    Values are in the OR relationship. The system does not verify the character set of values when searching for resources, but only verifies the length.
  --offset
    optional    string    body    Specifies the index position and offset. The query starts from the data after the first data offset. This parameter is unavailable when action is set to count.
    If action is set to filter, the default value is 0 which indicates that the query starts from the first data.
    The value must be a non-negative number.
  --sys_tags.[N].key
    optional    string    body    Specifies the tag key.
    It contains a maximum of 127 Unicode characters. A tag key cannot be left blank. (The character set of this parameter is not verified during the search.)
    The tag key cannot be left blank, empty strings, or spaces. Before you verify and use it, delete spaces at the beginning and end of the tag key.
  --sys_tags.[N].values.[N]
    optional    array<string>    body    Specifies the tag values.
    Each tag value contains a maximum of 255 Unicode characters. Before you verify and use it, delete spaces at the beginning and end of the tag value.
    The tag value can be an empty array but cannot be left blank. If values is left blank, it indicates any_value (querying any value).
    Values are in the OR relationship. The system does not verify the character set of values when searching for resources, but only verifies the length.
  --tags.[N].key
    optional    string    body    Specifies the tag key.
    It contains a maximum of 127 Unicode characters. A tag key cannot be left blank. (The character set of this parameter is not verified during the search.)
    The tag key cannot be left blank, empty strings, or spaces. Before you verify and use it, delete spaces at the beginning and end of the tag key.
  --tags.[N].values.[N]
    optional    array<string>    body    Specifies the tag values.
    Each tag value contains a maximum of 255 Unicode characters. Before you verify and use it, delete spaces at the beginning and end of the tag value.
    The tag value can be an empty array but cannot be left blank. If values is left blank, it indicates any_value (querying any value).
    Values are in the OR relationship. The system does not verify the character set of values when searching for resources, but only verifies the length.
  --tags_any.[N].key
    optional    string    body    Specifies the tag key.
    It contains a maximum of 127 Unicode characters. A tag key cannot be left blank. (The character set of this parameter is not verified during the search.)
    The tag key cannot be left blank, empty strings, or spaces. Before you verify and use it, delete spaces at the beginning and end of the tag key.
  --tags_any.[N].values.[N]
    optional    array<string>    body    Specifies the tag values.
    Each tag value contains a maximum of 255 Unicode characters. Before you verify and use it, delete spaces at the beginning and end of the tag value.
    The tag value can be an empty array but cannot be left blank. If values is left blank, it indicates any_value (querying any value).
    Values are in the OR relationship. The system does not verify the character set of values when searching for resources, but only verifies the length.
  --without_any_tag
    optional    boolean    body    The default value is false. The value can be true or false. When withoutAnyTag is set to true, ignore parameter verification on the tags, tagsAny, notTags, and notTagsAny.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud VPCEP ListResourceInstances --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud VPCEP ListResourceInstances --skeleton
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
    ],
    "without_any_tag": true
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
hcloud VPCEP ListResourceInstances --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  resources.[N].resource_id
    string    Indicates the resource ID, endpoint service ID, or endpoint ID.
  resources.[N].tags.[N].key
    string    Specifies the tag key.
    A tag key contains a maximum of 36 Unicode characters.
    It cannot be left blank. It cannot contain equal signs (=), asterisks (*), less than signs (<), greater than signs (>), backslashes (\), commas (,), vertical bars (|), and slashes (/), and the first and last characters cannot be spaces.
  resources.[N].tags.[N].value
    string    Specifies the tag key.
    A tag value contains a maximum of 43 Unicode characters and can be an empty string.
    It cannot contain equal signs (=), asterisks (*), less than signs(<), greater than signs (>), backslashes (\), commas (,), vertical bars (|), and slashes (/), and the first and last characters cannot be spaces.
  resources.[N].resource_name
    string    Resource name. If the resource does not have a name, the ID is returned.
  total_count
    integer    Specifies the total number of records.
```

## Output Examples

### Successful response example (HTTP 200)

```json
"– When **action** is set to **filter**:\n{\n\"resources\": [\n{\n\"resource_id\": \"cdfs_cefs_wesas_12_dsad\",\n\"resource_name\": \"resource1\",\n\"tags\": [\n{\n\"key\": \"key1\", \"value\": \"value1\"\n},\n{\n\"key\": \"key2\", \"value\": \"value1\"\n}\n]\n}\n],\n\"total_count\": 1000\n}"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
