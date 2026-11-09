# ListImageByTags

This API is used to filter or count images using tags or other conditions.

- Service: IMS (IMS)
- API Version: v2
- Request: `POST /v2/{{project_id}}/images/resource_instances/action`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --action
    required    string    body    Identifies the operation. This parameter is case sensitive and its value can be filter or count.
    The value filter indicates pagination query.
    The value count indicates that the total number of query results meeting the search criteria will be returned.
  --limit
    optional    string    body    Specifies the maximum number of query records. This parameter is invalid when action is set to count. If action is set to filter, the parameter limit takes effect and its default value is 10. The value of limit ranges from 1 to 1000.
  --matches.[N].key
    optional    string    body    Specifies the tag key.
  --matches.[N].value
    optional    string    body    Specifies the tag value.
  --not_tags.[N].key
    optional    string    body    Specifies the tag key. The tag key contains a maximum of 127 Unicode characters and cannot be left blank.
  --not_tags.[N].values.[N]
    optional    array<string>    body    Lists the tag values. Each value can contain a maximum of 255 Unicode characters. If this parameter is left blank, any value is matched. If multiple values are listed, images that have any of the values will be returned.
  --not_tags_any.[N].key
    optional    string    body    Specifies the tag key. The tag key contains a maximum of 127 Unicode characters and cannot be left blank.
  --not_tags_any.[N].values.[N]
    optional    array<string>    body    Lists the tag values. Each value can contain a maximum of 255 Unicode characters. If this parameter is left blank, any value is matched. If multiple values are listed, images that have any of the values will be returned.
  --offset
    optional    string    body    Specifies the index position. The query starts from the next image indexed by this parameter. This parameter is not required when data on the first page is queried, and it is invalid when action is set to count. If action is set to filter, the default value of offset is 0. The value of offset cannot be a negative number.
  --tags.[N].key
    optional    string    body    Specifies the tag key. The tag key contains a maximum of 127 Unicode characters and cannot be left blank.
  --tags.[N].values.[N]
    optional    array<string>    body    Lists the tag values. Each value can contain a maximum of 255 Unicode characters. If this parameter is left blank, any value is matched. If multiple values are listed, images that have any of the values will be returned.
  --tags_any.[N].key
    optional    string    body    Specifies the tag key. The tag key contains a maximum of 127 Unicode characters and cannot be left blank.
  --tags_any.[N].values.[N]
    optional    array<string>    body    Lists the tag values. Each value can contain a maximum of 255 Unicode characters. If this parameter is left blank, any value is matched. If multiple values are listed, images that have any of the values will be returned.
  --without_any_tag
    optional    boolean    body    If this parameter is set to true, all resources without tags are queried. In this case, the tag, not_tags, tags_any, and not_tags_any fields are ignored.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud IMS ListImageByTags --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IMS ListImageByTags --skeleton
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
        "key": "key1",
        "value": "value"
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
    ],
    "without_any_tag": true
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud IMS ListImageByTags --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  resources.[N].resource_id
    string    Specifies the image ID.
  resources.[N].resource_detail.status
    string    Specifies the image status.
  resources.[N].tags.[N].key
    string    Specifies the tag key.
  resources.[N].tags.[N].value
    string    Specifies the tag value.
  resources.[N].resource_name
    string    Specifies the image name.
  total_count
    integer    Specifies the total number of query records.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "total_count": 36
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
