# DeleteProvider

Deletes a provider. After the provider is deleted, all model records under the provider are automatically deleted, and the model delivery event is triggered again.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `DELETE /v3/ai-agents/model-providers/{{provider_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --provider_id
    required    string    path    Provider ID.
```

## Examples

```bash
hcloud Workspace DeleteProvider --cli-profile=profileName --provider_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
