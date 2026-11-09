# ListClustersByTags

This API is used to filter clusters by tag.

By default, clusters and tags are sorted in descending order of creation time.

- Service: MRS (MRS)
- API Version: v1
- Request: `POST /v1.1/{{project_id}}/clusters/resource_instances/action`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --action
    required    string    body    Operation to be performed. The operation can be **filter** or **count**.
    
    If the value is **filter**, pagination query is performed. If the value is **count**, the total number of records is returned based on the search criteria.
  --limit
    optional    integer    body    Number of records. This parameter is not available when **action** is set to **count**. 
    The default value is **1000** when **action** is set to **filter**. 
    The maximum value is **1000**, and the minimum value is **1**. 
    The value cannot be a negative number.
  --matches.[N].key
    optional    string    body    Key. Currently, only **resource_name** is available, indicating the cluster name. Other keys will be supported in the future.
  --matches.[N].value
    optional    string    body    Value. A value contains a maximum of 64 Unicode characters.
  --not_tags.[N].key
    optional    string    body    Key. A tag key cannot contain special characters (=*<>\,|/) or start or end with spaces.
  --not_tags.[N].values.[N]
    optional    array<string>    body    Value. A tag value cannot contain special characters (=*<>\,|/) or start or end with spaces.
  --not_tags_any.[N].key
    optional    string    body    Key. A tag key cannot contain special characters (=*<>\,|/) or start or end with spaces.
  --not_tags_any.[N].values.[N]
    optional    array<string>    body    Value. A tag value cannot contain special characters (=*<>\,|/) or start or end with spaces.
  --offset
    optional    integer    body    Index position. The query starts from the next piece of data indexed by this parameter. 
    This parameter is not required when you query data on the first page. 
    The value in the response body returned for querying data on the previous page will be passed to this parameter for querying data on subsequent pages. 
    This parameter is not available when **action** is set to **count**. If **action** is set to **filter**, the value must be a number, and the default value is **0**. 
    The value cannot be a negative number.
  --tags.[N].key
    optional    string    body    Key. A tag key cannot contain special characters (=*<>\,|/) or start or end with spaces.
  --tags.[N].values.[N]
    optional    array<string>    body    Value. A tag value cannot contain special characters (=*<>\,|/) or start or end with spaces.
  --tags_any.[N].key
    optional    string    body    Key. A tag key cannot contain special characters (=*<>\,|/) or start or end with spaces.
  --tags_any.[N].values.[N]
    optional    array<string>    body    Value. A tag value cannot contain special characters (=*<>\,|/) or start or end with spaces.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud MRS ListClustersByTags/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud MRS ListClustersByTags/v1 --skeleton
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
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud MRS ListClustersByTags/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  resources.[N].resource_id
    string    Resource ID.
  resources.[N].resource_detail
    string    Resource details.
  resources.[N].tags.[N].key
    string    Key. A tag key cannot contain special characters (=*<>\,|/) or start or end with spaces.
  resources.[N].tags.[N].value
    string    Value. A tag value cannot contain special characters (=*<>\,|/) or start or end with spaces.
  resources.[N].resource_name
    string    Resource name.
  total_count
    integer    Total number of resources.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "resources": [
    {
      "resource_detail": null,
      "resource_id": "cdfs_cefs_wesas_12_dsad",
      "resource_name": "clusterA",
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
  "total_count": "1000"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
