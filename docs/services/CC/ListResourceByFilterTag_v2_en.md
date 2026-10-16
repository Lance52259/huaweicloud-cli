# ListResourceByFilterTag

This API is used to query resources. This API is a historical API. You are advised to use the APIs described in "Querying Cloud Connections by Tag" and "Querying Bandwidth Packages by Tag".

- Service: CC (CC)
- API Version: v2
- Request: `POST /v3/{{domain_id}}/ccaas/{{resource_type}}/resource-instances/action`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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

1. Run `hcloud CC ListResourceByFilterTag/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CC ListResourceByFilterTag/v2 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "action": "value",
    "limit": 1,
    "matches": [
      {
        "key": "value",
        "value": "value"
      }
    ],
    "offset": 1,
    "tags": [
      {
        "key": "value",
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

```bash
hcloud CC ListResourceByFilterTag/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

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
