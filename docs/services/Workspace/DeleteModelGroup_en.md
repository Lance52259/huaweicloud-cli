# DeleteModelGroup

Deletes a model group. If the model group has been authorized and bound to an agent instance or desktop tag, the model group cannot be deleted. In this case, error 422 is returned.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `DELETE /v3/ai-agents/model-groups/{{group_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --group_id
    required    string    path    Model group ID.
```

## Examples

```bash
hcloud Workspace DeleteModelGroup --cli-profile=profileName --group_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
