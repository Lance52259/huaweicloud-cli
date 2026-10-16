# DeleteBasicPlugin

Delete Basic Plugin

- Service: CodeArtsPipeline (CodeArtsPipeline)
- API Version: v2
- Request: `DELETE /v3/{{domain_id}}/extension/info/delete`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --domain_id
    required    string    path    Domain ID
  --plugin_name
    required    string    query    The plugin name that needs to be deleted.
  --type
    required    string    query    Delete type, all represents deleting the entire plugin, single represents deleting a single plugin version.
  --version
    optional    string    query    The plugin version that needs to be removed.
```

## Examples

1. Run `hcloud CodeArtsPipeline DeleteBasicPlugin --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsPipeline DeleteBasicPlugin --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "domain_id": "value"
  },
  "query": {
    "plugin_name": "value",
    "type": "value",
    "version": "value"
  }
}
```

```bash
hcloud CodeArtsPipeline DeleteBasicPlugin --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
true
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
