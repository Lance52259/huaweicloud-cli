# ListPrivateNatsByTags

- This API is used to query private NAT gateways by tag.
- TMS uses this API to query and list private NAT gateways by tag.

- Service: NAT (NAT)
- API Version: v2
- Request: `POST /v3/{{project_id}}/private-nat-gateways/resource_instances/action`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --action
    required    string    body    Specifies the operation to perform. 
    The value can be:
    - filter: queries specific resources based on query criteria.
    - count: queries the total number of resources.
  --limit
    optional    string    body    Tags
  --matches.[N].key
    optional    string    body    Specifies the tag key used to search resources.
  --matches.[N].value
    optional    string    body    Specifies the tag value used to search resources.
  --not_tags.[N].key
    optional    string    body    Specifies the operation to perform, which can only be filter (filtering) or count (querying the total number).filter indicates pagination query. count indicates that the total number of query results meeting the search criteria will be returned.
  --not_tags.[N].values.[N]
    optional    array<string>    body    Specifies any tag that is included. Each tag can contain a maximum of 10 keys, and each key can contain a maximum of 10 values. The structure body cannot be missing, and the key cannot be left blank or set to an empty string. Keys must be unique and values of a key must be unique. Resources identified by different keys are in OR relationship, and values in one tag are in OR relationship. If no filtering condition is specified, full data is returned.
  --not_tags_any.[N].key
    optional    string    body    Specifies the operation to perform, which can only be filter (filtering) or count (querying the total number).filter indicates pagination query. count indicates that the total number of query results meeting the search criteria will be returned.
  --not_tags_any.[N].values.[N]
    optional    array<string>    body    Specifies any tag that is included. Each tag can contain a maximum of 10 keys, and each key can contain a maximum of 10 values. The structure body cannot be missing, and the key cannot be left blank or set to an empty string. Keys must be unique and values of a key must be unique. Resources identified by different keys are in OR relationship, and values in one tag are in OR relationship. If no filtering condition is specified, full data is returned.
  --offset
    optional    string    body    Specifies the request ID.
  --tags.[N].key
    optional    string    body    Specifies the operation to perform, which can only be filter (filtering) or count (querying the total number).filter indicates pagination query. count indicates that the total number of query results meeting the search criteria will be returned.
  --tags.[N].values.[N]
    optional    array<string>    body    Specifies any tag that is included. Each tag can contain a maximum of 10 keys, and each key can contain a maximum of 10 values. The structure body cannot be missing, and the key cannot be left blank or set to an empty string. Keys must be unique and values of a key must be unique. Resources identified by different keys are in OR relationship, and values in one tag are in OR relationship. If no filtering condition is specified, full data is returned.
  --tags_any.[N].key
    optional    string    body    Specifies the operation to perform, which can only be filter (filtering) or count (querying the total number).filter indicates pagination query. count indicates that the total number of query results meeting the search criteria will be returned.
  --tags_any.[N].values.[N]
    optional    array<string>    body    Specifies any tag that is included. Each tag can contain a maximum of 10 keys, and each key can contain a maximum of 10 values. The structure body cannot be missing, and the key cannot be left blank or set to an empty string. Keys must be unique and values of a key must be unique. Resources identified by different keys are in OR relationship, and values in one tag are in OR relationship. If no filtering condition is specified, full data is returned.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud NAT ListPrivateNatsByTags --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud NAT ListPrivateNatsByTags --skeleton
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
        "key": "key1",
        "values": [
          {}
        ]
      }
    ],
    "not_tags_any": [
      {
        "key": "key1",
        "values": [
          {}
        ]
      }
    ],
    "offset": "string",
    "tags": [
      {
        "key": "key1",
        "values": [
          {}
        ]
      }
    ],
    "tags_any": [
      {
        "key": "key1",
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
hcloud NAT ListPrivateNatsByTags --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  resources.[N].resource_detail
    object    Specifies details of a resource. This parameter is used for extension and is left blank by default.
  resources.[N].resource_id
    string    Specifies the resource ID.
  resources.[N].resource_name
    string    Specifies the resource name. This parameter is an empty string by default if there is no resource name.
  resources.[N].tags.[N].key
    string    Specifies the tag key.
  resources.[N].tags.[N].value
    string    Specifies the tag value.
  request_id
    string    Specifies the request ID.
  total_count
    integer    Specifies the total number of records.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "request_id": "a67262f6b7242d63d4ae95e41abf2790",
  "resources": [
    {
      "resource_detail": null,
      "resource_id": "e5ad289f-9c56-4daf-b08b-2e53a983473a",
      "resource_name": "nat_gateways",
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
  "total_count": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
