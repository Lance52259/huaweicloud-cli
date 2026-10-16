# PublishPluginBind

Plugin binding publisher

- Service: CodeArtsPipeline (CodeArtsPipeline)
- API Version: v2
- Request: `POST /v1/{{domain_id}}/agent-plugin/publish-plugin-bind`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --domain_id
    required    string    path    Domain ID
  --plugin_name
    required    string    body    **Definition:**
    Extension name.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
  --publisher_unique_id
    required    string    body    **Definition:**
    Publisher ID.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
  --version
    required    string    body    **Definition:**
    Version.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
```

## Examples

1. Run `hcloud CodeArtsPipeline PublishPluginBind --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsPipeline PublishPluginBind --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "plugin_name": "value",
    "publisher_unique_id": "value",
    "version": "value"
  },
  "path": {
    "domain_id": "value"
  }
}
```

```bash
hcloud CodeArtsPipeline PublishPluginBind --cli-profile=profileName --cli-jsonInput=request.json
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
