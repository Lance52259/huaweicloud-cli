# ListPLuginVersion

Query all version information of plugins

- Service: CodeArtsPipeline (CodeArtsPipeline)
- API Version: v2
- Request: `GET /v1/{{domain_id}}/agent-plugin/query`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --domain_id
    required    string    path    Domain ID
  --limit
    required    string    query    Limit
  --offset
    required    string    query    Offset
  --plugin_name
    required    string    query    Plugin Name
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsPipeline ListPLuginVersion --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsPipeline ListPLuginVersion --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "domain_id": "value"
  },
  "query": {
    "limit": "value",
    "offset": "value",
    "plugin_name": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsPipeline ListPLuginVersion --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": [
    {
      "active": 1,
      "business_type": "Normal",
      "business_type_display_name": "Normal",
      "create_time": "1699931374000",
      "creator": "devcloud_devcloud_h00485561_01",
      "description": "",
      "display_name": "hhjk",
      "icon_url": "",
      "maintainers": "[\"847a5317086c41798469d0868535943a\"]",
      "manifest_version": "3",
      "op_time": "1699931374000",
      "op_user": "devcloud_devcloud_h00485561_01",
      "plugin_attribution": "custom",
      "plugin_composition_type": "multi",
      "plugin_name": "fff",
      "publisher_unique_id": null,
      "refer_count": null,
      "runtime_attribution": "agent",
      "unique_id": "d4d18039ac4248b68d38aca463a0c35a",
      "usage_count": null,
      "version": "0.0.1",
      "version_attribution": "formal",
      "version_description": "",
      "version_state": "waiting",
      "workspace_id": "ce8df55870164338a72d7e828a966a2a"
    }
  ],
  "limit": 1,
  "offset": 0,
  "total": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
