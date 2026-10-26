# ListModulesDetail

Query plugin list

- Service: CodeArtsPipeline (CodeArtsPipeline)
- API Version: v2
- Request: `GET /v2/extensions/modules`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsPipeline ListModulesDetail --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsPipeline ListModulesDetail --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsPipeline ListModulesDetail --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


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
