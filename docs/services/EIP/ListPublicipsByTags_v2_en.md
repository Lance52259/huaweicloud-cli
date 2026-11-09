# ListPublicipsByTags

Query EIPs by tags.

- Service: EIP (EIP)
- API Version: v2
- Request: `POST /v2.0/{{project_id}}/publicips/resource_instances/action`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --action
    required    string    body    Operation
     filter: Pagination query
     count: Number of records to be queried
  --limit
    optional    integer    body    Number of query records. This parameter is not available when action is set to count.
  --matches.[N].key
    optional    string    body    Key. Currently, the tag key can only be the resource name.
  --matches.[N].value
    optional    string    body    Value. Each value can contain a maximum of 255 Unicode characters.
  --offset
    optional    integer    body    Index position. The query starts from the next data record indexed by this parameter. This parameter is not required when you query data on the first page. The value in the response returned for querying data on the previous page will be included in this parameter for querying data on subsequent pages. This parameter is not available when action is set to count.
  --tags.[N].key
    optional    string    body    Key. Each key contains a maximum of 127 Unicode characters and cannot be left blank. (This parameter is not verified during the search process.)
  --tags.[N].values.[N]
    optional    array<string>    body    List of values. Each value can contain a maximum of 255 Unicode characters. An empty list for values indicates any value. All values of a tag key are in the OR relationship.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud EIP ListPublicipsByTags/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud EIP ListPublicipsByTags/v2 --skeleton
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
        "key": "resource_name",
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
hcloud EIP ListPublicipsByTags/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  resources.[N].resource_detail
    object    Resource details. The value is a resource object used for extension, which is left blank by default.
  resources.[N].resource_id
    string    Resource ID
  resources.[N].resource_name
    string    Resource name. If there is no resource name, this parameter is an empty string by default.
  resources.[N].tags.[N].key
    string    Key. Each tag key of a resource must be unique.
  resources.[N].tags.[N].value
    string    List of values
  total_count
    integer    Total number of records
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
