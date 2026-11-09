# ListResourceInstances

This API is used to query resources in a project by tag.By default, resources and resource tags are in descending order of their creation time.

- Service: AS (AS)
- API Version: v1
- Request: `POST /autoscaling-api/v1/{{project_id}}/{{resource_type}}/resource_instances/action`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --resource_type
    required    string    path    Specifies the resource type. The options are as follows: scaling_group_tag (AS groups) and scaling_configuration_tag (AS configurations).
  --action
    required    string    body    Specifies the operation, which can be filter or count.filter: indicates that resources are filtered by tag and the resources meeting the search criteria are returned on pages.count: indicates that resources are searched by tag and the number of resources meeting the search criteria is returned.
  --limit
    optional    string    body    Specifies the maximum number of query records. The maximum value is 1,000, and the minimum value is 1.If action is set to count, this parameter is invalid.If action is set to filter, the default value is 1000.
  --marker
    optional    string    body    Marks the paging location (index position). You are advised to use the offset parameter to set the index position.Marks the paging location (resource ID or index location).
  --matches.[N].key
    optional    string    body    Specifies the key based on which to query resources.
    
    The parameter value can only be resource_name.
  --matches.[N].value
    optional    string    body    Specifies the value. The value is a fixed dictionary value. A value contains a maximum of 255 Unicode characters. If the value is an empty string or resource_id, exact match is used.
  --not_tags.[N].key
    optional    string    body    Specifies the tag key. It contains a maximum of 36 Unicode characters. It cannot be left blank (This parameter is not verified in the search process.) A maximum of 10 keys are allowed and the key cannot be left blank or an empty string. Each key must be unique.
  --not_tags.[N].values.[N]
    optional    array<string>    body    Specifies tag values. A value contains a maximum of 43 Unicode characters. A key contains a maximum of 10 values. Each value of the same key must be unique.
  --not_tags_any.[N].key
    optional    string    body    Specifies the tag key. It contains a maximum of 36 Unicode characters. It cannot be left blank (This parameter is not verified in the search process.) A maximum of 10 keys are allowed and the key cannot be left blank or an empty string. Each key must be unique.
  --not_tags_any.[N].values.[N]
    optional    array<string>    body    Specifies tag values. A value contains a maximum of 43 Unicode characters. A key contains a maximum of 10 values. Each value of the same key must be unique.
  --offset
    optional    string    body    Specifies the index position. The query starts from the next image indexed by this parameter. The value must be a non-negative number.You do not need to specify this parameter when querying resources on the first page. When you query resources on subsequent pages, set offset to the location returned in the response body for the previous query.If the action value is count, this parameter is invalid.If the action value is filter, the default value is 0.
  --tags.[N].key
    optional    string    body    Specifies the tag key. It contains a maximum of 36 Unicode characters. It cannot be left blank (This parameter is not verified in the search process.) A maximum of 10 keys are allowed and the key cannot be left blank or an empty string. Each key must be unique.
  --tags.[N].values.[N]
    optional    array<string>    body    Specifies tag values. A value contains a maximum of 43 Unicode characters. A key contains a maximum of 10 values. Each value of the same key must be unique.
  --tags_any.[N].key
    optional    string    body    Specifies the tag key. It contains a maximum of 36 Unicode characters. It cannot be left blank (This parameter is not verified in the search process.) A maximum of 10 keys are allowed and the key cannot be left blank or an empty string. Each key must be unique.
  --tags_any.[N].values.[N]
    optional    array<string>    body    Specifies tag values. A value contains a maximum of 43 Unicode characters. A key contains a maximum of 10 values. Each value of the same key must be unique.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud AS ListResourceInstances --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud AS ListResourceInstances --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "action": "filter",
    "limit": "100",
    "marker": "string",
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
hcloud AS ListResourceInstances --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  resources.[N].resource_id
    string    Specifies the resource ID.
  resources.[N].resource_detail
    string    Specifies the resource details.
  resources.[N].tags.[N].key
    string    Specifies the tag key. It contains a maximum of 36 Unicode characters.
  resources.[N].tags.[N].value
    string    Specifies the tag value. It contains a maximum of 36 Unicode characters.
  resources.[N].resource_name
    string    Specifies the resource name. If there is no resource, this parameter is an empty string by default.
  total_count
    integer    Specifies the total number of records. When action is set to count, only this parameter is returned. The values of resources and marker are not returned.
  marker
    string    Specifies the paging location identifier.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "marker": "2",
  "resources": [
    {
      "resource_detail": "SCALING_GROUP_TAG",
      "resource_id": "64af4b6f-ec51-4436-8004-7a8f30080c87",
      "resource_name": "as_scaling_group_1",
      "tags": [
        {
          "key": "key",
          "value": "value"
        }
      ]
    },
    {
      "resource_detail": "SCALING_GROUP_TAG",
      "resource_id": "7122ef51-604b-40e7-b9b2-1de4cd78dc60",
      "resource_name": "as_scaling_group_2",
      "tags": [
        {
          "key": "key",
          "value": "value"
        }
      ]
    }
  ],
  "total_count": 2
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
