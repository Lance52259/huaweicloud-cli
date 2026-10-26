# DeletePluginDraft

Delete plugin draft

- Service: CodeArtsPipeline (CodeArtsPipeline)
- API Version: v2
- Request: `DELETE /v1/{{domain_id}}/agent-plugin/delete-draft`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --domain_id
    required    string    path    Domain ID
  --plugin_name
    required    string    query    Plugin Name
  --version
    required    string    query    Version
```

## Examples

```bash
hcloud CodeArtsPipeline DeletePluginDraft --cli-profile=profileName --domain_id=value --plugin_name=value --version=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
true
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
