# ListBasePlugins

List Base Plugins

- Service: CodeArtsPipeline (CodeArtsPipeline)
- API Version: v2
- Request: `GET /v1/{{domain_id}}/relation/plugin/single`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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

1. Run `hcloud CodeArtsPipeline ListBasePlugins --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsPipeline ListBasePlugins --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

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

```bash
hcloud CodeArtsPipeline ListBasePlugins --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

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
