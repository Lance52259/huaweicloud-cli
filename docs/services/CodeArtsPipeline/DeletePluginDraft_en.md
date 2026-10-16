# DeletePluginDraft

Delete plugin draft

- Service: CodeArtsPipeline (CodeArtsPipeline)
- API Version: v2
- Request: `DELETE /v1/{{domain_id}}/agent-plugin/delete-draft`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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
