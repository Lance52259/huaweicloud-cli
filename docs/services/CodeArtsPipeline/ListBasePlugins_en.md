# ListBasePlugins

List Base Plugins

- Service: CodeArtsPipeline (CodeArtsPipeline)
- API Version: v2
- Request: `GET /v1/{{domain_id}}/relation/plugin/single`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --domain_id
    required    string    path    Domain ID
  --attribution
    required    string    query    Plugin attribution, optional for official or published
  --limit
    required    string    query    Limit
  --offset
    required    string    query    Offset
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsPipeline ListBasePlugins --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsPipeline ListBasePlugins --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "domain_id": "value"
  },
  "query": {
    "attribution": "value",
    "limit": "value",
    "offset": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsPipeline ListBasePlugins --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": [
    {
      "description": "Execute Shell",
      "display_name": "Execute Shell",
      "icon_url": "",
      "manifest_version": "3",
      "name": "official_shell_plugin",
      "plugin_attribution": "official",
      "publisher_id": null
    },
    {
      "description": 111,
      "display_name": 2307251,
      "icon_url": "/api/v1/*/common/get-plugin-icon?object_key=test_plugin_230725-b7b10ddbbae14356ab16d649a43d7776-20210811-153521(WeLinkPC).png-ce8df55870164338a72d7e828a966a2a\u0026icon_type=plugin",
      "manifest_version": "3",
      "name": "test_plugin_230725",
      "plugin_attribution": "official",
      "publisher_id": null
    },
    {
      "description": "git clone",
      "display_name": "official_git_clone",
      "icon_url": "",
      "manifest_version": null,
      "name": "official_git_clone",
      "plugin_attribution": "official",
      "publisher_id": null
    }
  ],
  "limit": 10,
  "offset": 0,
  "total": 3
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
