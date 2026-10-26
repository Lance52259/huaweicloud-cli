# DeleteImChannel

Deletes the IM channel configuration of a platform from a specified agent instance.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `DELETE /v3/ai-agents/{{id}}/im-channels/{{platform}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
