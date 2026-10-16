# CollectAllResourcesSummary

Query the resource overview of the current account. The current user must have the rc::listResourceSummary permission.

- Service: RC (RC)
- API Version: v1
- Request: `GET /v1/resource-center/all-resources/summary`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --ep_id.[N]
    optional    array<string>    query    Enterprise project ID list
  --name
    optional    string    query    Resource name
  --project_id.[N]
    optional    array<string>    query    Project ID
  --region_id.[N]
    optional    array<string>    query    Region ID list
  --tags.[N]
    optional    array<string>    query    Tag list
  --type.[N]
    optional    array<string>    query    Resource type (provider.type)
```

## Examples

1. Run `hcloud RC CollectAllResourcesSummary --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RC CollectAllResourcesSummary --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "query": {
    "ep_id.[N]": [
      "value1"
    ],
    "name": "value",
    "project_id.[N]": [
      "value1"
    ],
    "region_id.[N]": [
      "value1"
    ],
    "tags.[N]": [
      "value1"
    ],
    "type.[N]": [
      "value1"
    ]
  }
}
```

```bash
hcloud RC CollectAllResourcesSummary --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "provider": "obs",
    "types": [
      {
        "regions": [
          {
            "count": 5,
            "region_id": "regionid1"
          }
        ],
        "type": "buckets"
      }
    ]
  },
  {
    "provider": "ecs",
    "types": [
      {
        "regions": [
          {
            "count": 1,
            "region_id": "regionid2"
          }
        ],
        "type": "cloudservers"
      }
    ]
  }
]
```
### Error response example (HTTP 400)

```json
{
  "details": [
    {
      "error_code": "string",
      "error_msg": "string"
    }
  ],
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 403)

```json
{
  "details": [
    {
      "error_code": "string",
      "error_msg": "string"
    }
  ],
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 500)

```json
{
  "details": [
    {
      "error_code": "string",
      "error_msg": "string"
    }
  ],
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
