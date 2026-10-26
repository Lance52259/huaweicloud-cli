# ListEndpointsDetails

Query extension point list

- Service: CodeArtsPipeline (CodeArtsPipeline)
- API Version: v2
- Request: `GET /v1/serviceconnection/endpoints`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsPipeline ListEndpointsDetails --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsPipeline ListEndpointsDetails --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsPipeline ListEndpointsDetails --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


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
