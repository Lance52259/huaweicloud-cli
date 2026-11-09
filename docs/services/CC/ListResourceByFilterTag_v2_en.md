# ListResourceByFilterTag

This API is used to query resources. This API is a historical API. You are advised to use the APIs described in "Querying Cloud Connections by Tag" and "Querying Bandwidth Packages by Tag".

- Service: CC (CC)
- API Version: v2
- Request: `POST /v3/{{domain_id}}/ccaas/{{resource_type}}/resource-instances/action`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --domain_id
    required    string    path    Account ID.
  --resource_type
    required    string    path    Resource type.
    
    - **cloud-connection**: cloud connection
    - **bandwidth-package**: bandwidth package
  --action
    optional    string    body    Action. 
    
    - **filter**: queries specific resources based on query criteria. 
    - **count**: queries the total number of resources.
  --limit
    optional    integer    body    Maximum records that can be displayed on one page.
  --matches.[N].key
    optional    string    body    Tag key.
  --matches.[N].value
    optional    string    body    Tag value.
  --offset
    optional    integer    body    Query result offset.
  --tags.[N].key
    optional    string    body    Tag key.
  --tags.[N].values.[N]
    optional    array<string>    body    List of values with the same key.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CC ListResourceByFilterTag/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CC ListResourceByFilterTag/v2 --skeleton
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
    "domain_id": "value",
    "resource_type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CC ListResourceByFilterTag/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  resources.[N].resource_id
    string    Resource ID.
  resources.[N].resource_name
    string    Resource name.
  resources.[N].resource_detail
    string    Resource details.
  resources.[N].tags.[N].key
    string    Tag key.
  resources.[N].tags.[N].value
    string    Tag value.
  request_id
    string    Request ID.
  total_count
    integer    Total number of resources that meet the query criteria.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "request_id": "XXX",
  "resources": [
    {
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
