# ListModulesDetail

Query plugin list

- Service: CodeArtsPipeline (CodeArtsPipeline)
- API Version: v2
- Request: `GET /v2/extensions/modules`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --locations.[N]
    required    array<string>    query    Extension point
  --limit
    optional    integer    query    Items per page
  --name
    optional    string    query    Name
  --offset
    optional    integer    query    Page number
  --productLine
    optional    string    query    Product line
  --project_uuid
    optional    string    query    Project UUID
  --region_name
    optional    string    query    Region name
  --tags.[N]
    optional    array<string>    query    Tags
```

## Examples

1. Run `hcloud CodeArtsPipeline ListModulesDetail --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsPipeline ListModulesDetail --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "query": {
    "limit": 1,
    "locations.[N]": [
      "value1"
    ],
    "name": "value",
    "offset": 1,
    "productLine": "value",
    "project_uuid": "value",
    "region_name": "value",
    "tags.[N]": [
      "value1"
    ]
  }
}
```

```bash
hcloud CodeArtsPipeline ListModulesDetail --cli-profile=profileName --cli-jsonInput=request.json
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
    "test": {
      "data": [],
      "total": 0
    }
  },
  "status": "success"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
