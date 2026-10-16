# DeleteImChannel

Deletes the IM channel configuration of a platform from a specified agent instance.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `DELETE /v3/ai-agents/{{id}}/im-channels/{{platform}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --id
    required    string    path    Primary key ID of the agent instance.
  --platform
    required    string    path    IM platform type. The value can be **wecom**, **feishu**, or **dingtalk-connector**.
```

## Examples

```bash
hcloud Workspace DeleteImChannel --cli-profile=profileName --id=value --platform=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
