# ListSecurityGroupsByTags

This API is used to query security group by tag.

- Service: VPC (VPC)
- API Version: v2
- Request: `POST /v2.0/{{project_id}}/security-groups/resource_instances/action`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --action
    required    string    body    Operation
    The value can be filter or count.
  --limit
    optional    integer    body    Number of records to be queried.
    Value range: 1 to 1000
    This parameter is not available when action is set to count. The default value is 1000 when action is set to filter.
  --matches.[N].key
    optional    string    body    Key. The tag key can only be the resource name.
  --matches.[N].value
    optional    string    body    Value. Each value can contain a maximum of 255 Unicode characters and cannot contain special characters, such as dollar signs ($), hyphens (-), periods (.), or slashes (/).
  --offset
    optional    integer    body    Index position. The query starts from the next data record indexed by this parameter. You do not need to specify this parameter when you query resources on the first page. When you query resources on subsequent pages, set this parameter to the location returned in the response body for the previous query.
    This parameter is not available when action is set to count. If action is set to filter, the value must be a number, and the default value is 0. The value cannot be a negative number.
  --tags.[N].key
    optional    string    body    Tag key.
    The key cannot be left blank.
  --tags.[N].values.[N]
    optional    array<string>    body    Tag values.
    If values are null, it indicates any_value. All values of a tag key are in the OR relationship.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud VPC ListSecurityGroupsByTags/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud VPC ListSecurityGroupsByTags/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "action": "filter",
    "limit": 0,
    "matches": [
      {
        "key": "string",
        "value": "string"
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
hcloud VPC ListSecurityGroupsByTags/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  resources.[N].resource_detail
    object    Resource details used for extension, which is left blank by default.
  resources.[N].resource_id
    string    Resource ID
  resources.[N].resource_name
    string    Resource name. If there is no resource name, this parameter is an empty string by default.
  resources.[N].tags.[N].key
    string    Tag key.
    The key must be unique for each resource.
  resources.[N].tags.[N].value
    string    Tag value
  total_count
    integer    Number of resources.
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
