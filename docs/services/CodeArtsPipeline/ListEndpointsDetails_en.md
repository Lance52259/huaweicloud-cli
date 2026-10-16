# ListEndpointsDetails

Query extension point list

- Service: CodeArtsPipeline (CodeArtsPipeline)
- API Version: v2
- Request: `GET /v1/serviceconnection/endpoints`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_uuid
    required    string    query    Project UUID
  --region_name
    required    string    query    Region name
  --limit
    optional    integer    query    Items per page
  --module_id
    optional    string    query    Module ID
  --offset
    optional    integer    query    Page number
```

## Examples

1. Run `hcloud CodeArtsPipeline ListEndpointsDetails --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsPipeline ListEndpointsDetails --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "query": {
    "limit": 1,
    "module_id": "value",
    "offset": 1,
    "project_uuid": "value",
    "region_name": "value"
  }
}
```

```bash
hcloud CodeArtsPipeline ListEndpointsDetails --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "error": null,
  "result": {
    "endpoints": [
      {
        "created_by": {
          "user_id": "user_id",
          "username": "user_01"
        },
        "data": {
          "key1": "value1",
          "key2": "value2"
        },
        "name": "test",
        "project_uuid": "6cb920b7932948a3ade7ec1d712494eb",
        "region_name": "regionName",
        "url": "https://test.com",
        "uuid": "c6bbed0feaea4c6aa24da7fd86b886e8"
      }
    ]
  },
  "status": "success"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
