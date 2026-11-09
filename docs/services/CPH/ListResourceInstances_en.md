# ListResourceInstances

This API is used to query resources.

- Service: CPH (CPH)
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
    required    string    path    Specifies the resource type.
    
    **cph-server**: cloud phone server
  --action
    required    string    body    Specifies the operation to be performed. The operation can be **filter** or **count**. **filter** indicates pagination query. **count** indicates that the total number of query results meeting the search criteria will be returned.
  --limit
    optional    string    body    Specifies the maximum number of records to be queried.
    
    If you set **action** to **count**, this parameter is not required.
    
    If you set **action** to **filter**, this parameter takes effect. The value ranges from **1** to **1000** (default).
  --matches.[N].key
    optional    string    body    Specifies the key. 
    
    **key** can only be **resource_name**. In such a case, **value** is the resource name.
  --matches.[N].value
    optional    string    body    Specifies the value.
    
    **key** can only be **resource_name**. In such a case, **value** is the resource name.
  --offset
    optional    string    body    Specifies where the query starts. The query starts from the next data record indexed by this parameter. You do not need to specify this parameter when querying resources on the first page. When you query resources on subsequent pages, set this parameter to the location returned in the response body for the previous query.If you set **action** to **count**, this parameter is not required.If you set **action** to **filter**, **offset** is **0** by default. The **offset** value must be a positive number.
  --tags.[N].key
    optional    string    body    Specifies the tag key.
    
    - A key can contain a maximum of 127 Unicode characters.
    
    - **key** must be specified.
  --tags.[N].values.[N]
    optional    array<string>    body    Specifies the tag value list.
    
    - A maximum of 10 values are supported.
    
    - Values of the same tag must be unique.
    
    - Each tag value can contain a maximum of 255 Unicode characters.
    
    - If this parameter is left blank, any value can be used.
    
    - All values of a tag key are in the OR relationship.
  --without_any_tag
    optional    boolean    body    Specifies any tag that is not contained. If this parameter is set to **true**, all resources without tags are queried.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CPH ListResourceInstances --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CPH ListResourceInstances --skeleton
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
        "key": "resource_name",
        "value": "string"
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
hcloud CPH ListResourceInstances --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  resources.[N].resource_id
    string    Specifies the resource ID.
  resources.[N].resource_detail
    string    Specifies resource details.
  resources.[N].resource_name
    string    Specifies the resource name.
  resources.[N].tags.[N].key
    string    Specifies the tag key.
    
    - A key can contain a maximum of 127 Unicode characters.
    - A key cannot be left blank, start or end with a space, nor start with **_sys_**. A key can contain letters, digits, spaces, and special characters _.:=+-@ of any language.
  resources.[N].tags.[N].value
    string    Specifies the list of tag values.
    
    - Each tag value can contain a maximum of 255 Unicode characters.
    - A tag value cannot be left blank nor start or end with a space. It can contain letters, digits, spaces, and special characters _.:=+-@.
  total_count
    integer    Total number of resources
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
