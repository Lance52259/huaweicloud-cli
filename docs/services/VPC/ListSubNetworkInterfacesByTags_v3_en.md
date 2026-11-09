# ListSubNetworkInterfacesByTags

This API is used to query supplementary network interfaces by tag.

- Service: VPC (VPC)
- API Version: v3
- Request: `POST /v3/{{project_id}}/sub-network-interfaces/resource-instances/filter`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    optional    string    query    **Definition**
    Number of records returned by a query.
    **Constraints**
    N/A
    **Range**
    1 to 1000
    **Default Value**
    1000
  --offset
    optional    integer    query    **Definition**
    Index offset. The query starts from the next piece of data indexed by this parameter.
    **Constraints**
    The value must be a non-negative integer.
    **Range**
    N/A
    **Default Value**
    **0**: The query starts from the first data record.
  --matches.[N].key
    optional    string    body    Tag key. Currently, the tag key can only be the resource name.
    Maximum length: 128
  --matches.[N].value
    optional    string    body    Tag value. Each value can contain a maximum of 255 Unicode characters.
    Maximum length: 255
  --not_tags.[N].key
    optional    string    body    Tag key
    The key cannot be left blank.
    Maximum length: 128
  --not_tags.[N].values.[N]
    optional    array<string>    body    Tag values. If values is left blank, it indicates any_value (querying any value). The values are in the OR relationship.
    Maximum length: 255
  --not_tags_any.[N].key
    optional    string    body    Tag key
    The key cannot be left blank.
    Maximum length: 128
  --not_tags_any.[N].values.[N]
    optional    array<string>    body    Tag values. If values is left blank, it indicates any_value (querying any value). The values are in the OR relationship.
    Maximum length: 255
  --sys_tags.[N].key
    optional    string    body    Tag key
    The key cannot be left blank.
    Maximum length: 128
  --sys_tags.[N].values.[N]
    optional    array<string>    body    Tag values. If values is left blank, it indicates any_value (querying any value). The values are in the OR relationship.
    Maximum length: 255
  --tags.[N].key
    optional    string    body    Tag key
    The key cannot be left blank.
    Maximum length: 128
  --tags.[N].values.[N]
    optional    array<string>    body    Tag values. If values is left blank, it indicates any_value (querying any value). The values are in the OR relationship.
    Maximum length: 255
  --tags_any.[N].key
    optional    string    body    Tag key
    The key cannot be left blank.
    Maximum length: 128
  --tags_any.[N].values.[N]
    optional    array<string>    body    Tag values. If values is left blank, it indicates any_value (querying any value). The values are in the OR relationship.
    Maximum length: 255
  --without_any_tag
    optional    boolean    body    Resources that do not contain any tag listed in without_any_tag will be returned. If this parameter is set to true, all resources without any tag specified in without_any_tag are queried. In this case, tags, tags_any, not_tags, and not_tags_any need to be ignored.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud VPC ListSubNetworkInterfacesByTags/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud VPC ListSubNetworkInterfacesByTags/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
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
    "project_id": "value"
  },
  "query": {
    "limit": "value",
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud VPC ListSubNetworkInterfacesByTags/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  resources.[N].resource_id
    string    Resource ID
  resources.[N].resource_detail
    string    Resource details that are used for extension. This parameter is left blank by default.
  resources.[N].resource_name
    string    Resource name. This parameter is an empty string by default if there is no resource name.
  resources.[N].tags.[N].key
    string    Tag key.
    The key of the same resource must be unique.
  resources.[N].tags.[N].value
    string    Tag value
  resources.[N].sys_tags.[N].key
    string    Tag key.
    The key of the same resource must be unique.
  resources.[N].sys_tags.[N].value
    string    Tag value
  total_count
    integer    Resource quantity
  request_id
    string    Request ID
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "request_id": "d31cb32ca06f3c1a294fa24e6cbc5a56",
  "resources": [
    {
      "resource_detail": "",
      "resource_id": "41b70477-917b-5a1d-1e96-5f10d430bb31",
      "resource_name": "",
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
