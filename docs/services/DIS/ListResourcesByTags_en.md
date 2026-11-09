# ListResourcesByTags

This API is used to filter resources (streams) by tag.

- Service: DIS (DIS)
- API Version: v2
- Request: `POST /v2/{{project_id}}/stream/resource_instances/action`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --action
    required    string    body    Operation to be performed. The value can be **filter** or **count**.
    
    - **filter**: pagination query
    - **count**: total number of returned records that meet the query criteria.
  --limit
    optional    string    body    Number of records to be queried. This parameter is not available when **action** is set to **count**. The default value is **1000** when **action** is set to **filter**. The maximum value is **1000**, and the minimum value is **1**. The value cannot be a negative number.
  --matches
    optional    string    body    Search criteria. The tag key is the field to match. Currently, only **resource_name** is supported. The tag value indicates the value to be matched. This field is a fixed dictionary value.
  --not_tags.[N].key
    optional    string    body    Tag key.
    
    - It cannot be left blank.
    
    - It must be unique for each resource.
    
    - It can contain uppercase and lowercase letters, digits, hyphens (-), underscores (_), and Unicode characters (\u4E00-\u9FFF).
  --not_tags.[N].values.[N]
    optional    array<string>    body    Tag values.
    
    If the value list is empty, this parameter indicates **any_value**. The values are in the OR relationship.
  --not_tags_any.[N].key
    optional    string    body    Tag key.
    
    - It cannot be left blank.
    
    - It must be unique for each resource.
    
    - It can contain uppercase and lowercase letters, digits, hyphens (-), underscores (_), and Unicode characters (\u4E00-\u9FFF).
  --not_tags_any.[N].values.[N]
    optional    array<string>    body    Tag values.
    
    If the value list is empty, this parameter indicates **any_value**. The values are in the OR relationship.
  --offset
    optional    string    body    Index position. The query starts from the next data record indexed by this parameter. This parameter is not required when you query data on the first page. The value in the response returned for querying data on the previous page will be included in this parameter for querying data on subsequent pages. This parameter is not available when **action** is set to **count**. If **action** is set to **filter**, the value must be a number, and the default value is **0**. The value cannot be a negative number.
  --tags.[N].key
    optional    string    body    Tag key.
    
    - It cannot be left blank.
    
    - It must be unique for each resource.
    
    - It can contain uppercase and lowercase letters, digits, hyphens (-), underscores (_), and Unicode characters (\u4E00-\u9FFF).
  --tags.[N].values.[N]
    optional    array<string>    body    Tag values.
    
    If the value list is empty, this parameter indicates **any_value**. The values are in the OR relationship.
  --tags_any.[N].key
    optional    string    body    Tag key.
    
    - It cannot be left blank.
    
    - It must be unique for each resource.
    
    - It can contain uppercase and lowercase letters, digits, hyphens (-), underscores (_), and Unicode characters (\u4E00-\u9FFF).
  --tags_any.[N].values.[N]
    optional    array<string>    body    Tag values.
    
    If the value list is empty, this parameter indicates **any_value**. The values are in the OR relationship.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DIS ListResourcesByTags --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DIS ListResourcesByTags --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "action": "filter",
    "limit": "string",
    "matches": "string",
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
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DIS ListResourcesByTags --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  resources.[N].resource_id
    string    Resource ID
  resources.[N].resource_name
    string    Resource name. This parameter is an empty string by default if there is no resource name.
  resources.[N].resource_detail
    string    Resource details. It is a resource object used for extension and is empty by default.
  resources.[N].tags
    string    List of tags. If no tag is matched, an empty array is returned.
  total_count
    string    Number of resources
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "resources": [
    {
      "resource_detail": null,
      "resource_id": "cdfs_cefs_wesas_12_dsad",
      "resource_name": "resouece1",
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
