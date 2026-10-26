# ListResourceInstances

This API is used to query resources by tag.

- Service: SMN (SMN)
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
    required    string    path    Specifies the resource type. Possible values are:
    
    smn_topic: topic
    
    smn_sms: SMS
    
    smn_application: mobile push
  --action
    required    string    body    Specifies the operation to be performed. The value can be filter (filtering) or count (querying the total number).
    filter indicates pagination query. count indicates that the total number of query results meeting the search criteria will be returned.
  --limit
    optional    string    body    Specifies the maximum number of resources to be queried.
    
    If action is set to count, this parameter does not take effect.
    
    If you set action to filter, the value of this parameter is 1000 by default. The maximum value of limit is 1000 and the minimum value is 1.
  --matches.[N].key
    optional    string    body    Specifies the key field to be matched.
    
    key can only be resource_name. In such a case, value is the ECS name.
    
    - The key must be unique, and the value is used for matching.
    
    - The key field is a fixed dictionary value.
    
    - key cannot be left blank.
  --matches.[N].value
    optional    string    body    Specifies the value.
    
    key can only be resource_name. In such a case, value is the ECS name.
    
    - It can contain a maximum of 255 Unicode characters.
    
    - This field cannot be left blank.
  --not_tags.[N].key
    optional    string    body    Specifies the tag key.
    
    - A key can contain a maximum of 128 Unicode characters.
    
    - key must be specified.
  --not_tags.[N].values.[N]
    optional    array<string>    body    Specifies the tag values.
    
    - Each tag contains a maximum of 10 values.
    
    - Values of the same tag must be unique.
    
    - It can contain a maximum of 256 Unicode characters.
    
    - If this parameter is left blank, any value can be used.
    
    - All values of a tag key are in the OR relationship.
  --not_tags_any.[N].key
    optional    string    body    Specifies the tag key.
    
    - A key can contain a maximum of 128 Unicode characters.
    
    - key must be specified.
  --not_tags_any.[N].values.[N]
    optional    array<string>    body    Specifies the tag values.
    
    - Each tag contains a maximum of 10 values.
    
    - Values of the same tag must be unique.
    
    - It can contain a maximum of 256 Unicode characters.
    
    - If this parameter is left blank, any value can be used.
    
    - All values of a tag key are in the OR relationship.
  --offset
    optional    string    body    Specifies the index position. The query starts from the next data record indexed by this parameter. You do not need to specify this parameter when you query resources on the first page. When you query resources on subsequent pages, set this parameter to the location returned in the response body for the previous query.If action is set to count, this parameter does not take effect.If you set action to filter, the offset value is 0 by default. The offset value cannot be a negative integer.
  --tags.[N].key
    optional    string    body    Specifies the tag key.
    
    - A key can contain a maximum of 128 Unicode characters.
    
    - key must be specified.
  --tags.[N].values.[N]
    optional    array<string>    body    Specifies the tag values.
    
    - Each tag contains a maximum of 10 values.
    
    - Values of the same tag must be unique.
    
    - It can contain a maximum of 256 Unicode characters.
    
    - If this parameter is left blank, any value can be used.
    
    - All values of a tag key are in the OR relationship.
  --tags_any.[N].key
    optional    string    body    Specifies the tag key.
    
    - A key can contain a maximum of 128 Unicode characters.
    
    - key must be specified.
  --tags_any.[N].values.[N]
    optional    array<string>    body    Specifies the tag values.
    
    - Each tag contains a maximum of 10 values.
    
    - Values of the same tag must be unique.
    
    - It can contain a maximum of 256 Unicode characters.
    
    - If this parameter is left blank, any value can be used.
    
    - All values of a tag key are in the OR relationship.
  --without_any_tag
    optional    boolean    body    No tag is contained. If this parameter is set to **true**, all resources without tags are queried. In this case, the **tags**, **tags_any**, **not_tags**, and **not_tags_any** fields are ignored.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SMN ListResourceInstances --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SMN ListResourceInstances --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "action": "value",
    "limit": "value",
    "matches": [
      {
        "key": "value",
        "value": "value"
      }
    ],
    "not_tags": [
      {
        "key": "value",
        "values": [
          {}
        ]
      }
    ],
    "not_tags_any": [
      {
        "key": "value",
        "values": [
          {}
        ]
      }
    ],
    "offset": "value",
    "tags": [
      {
        "key": "value",
        "values": [
          {}
        ]
      }
    ],
    "tags_any": [
      {
        "key": "value",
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
hcloud SMN ListResourceInstances --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  resources.[N].resource_id
    string    Specifies the resource ID.
  resources.[N].resource_detail.enterprise_project_id
    string    Specifies the enterprise project ID.
  resources.[N].resource_detail.detailId
    string    Specifies the details ID.
  resources.[N].resource_detail.topic_urn
    string    Specifies the unique identifier of the topic.
  resources.[N].resource_detail.display_name
    string    Specifies the display name.
  resources.[N].tags.[N].key
    string    The tag key.
    
    - A key can contain a maximum of 128 Unicode characters.
    
    - The tag key cannot be left blank.
  resources.[N].tags.[N].value
    string    The tag value.
    
    - Each tag value can contain a maximum of 256 Unicode characters.
  resources.[N].resource_name
    string    Specifies the resource name.
  total_count
    integer    Specifies the total number of records.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "resources": [
    {
      "resource_detail": {
        "display_name": "testtest",
        "enterprise_project_id": "0",
        "topic_urn": "urn:smn:regionId:f96188c7ccaf4ffba0c9aa149ab2bd57:resource1"
      },
      "resource_id": "cffe4fc4c9a54219b60dbaf7b586e132",
      "resource_name": "resource1",
      "tags": [
        {
          "key": "key1",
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
