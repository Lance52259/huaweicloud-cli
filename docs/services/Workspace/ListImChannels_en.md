# ListImChannels

Lists IM channels configured for an agent instance based on the primary key ID of the agent instance.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v3/ai-agents/{{id}}/im-channels`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --id
    required    string    path    Primary key ID of the agent instance.
```

## Examples

```bash
hcloud Workspace ListImChannels --cli-profile=profileName --id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  im_channels.[N].platform
    string    IM platform type. The value can be **wecom**, **feishu**, or **dingtalk-connector**.
  im_channels.[N].enabled
    boolean    Whether the status is enabled.
  im_channels.[N].client_id
    string    Client ID.
  im_channels.[N].platform_specific.{*}
    string    Extended platform configuration.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "im_channels": [
    {
      "client_id": "cli_xxxxx",
      "enabled": true,
      "platform": "feishu",
      "platform_specific": {
        "app_id": "app_123"
      }
    },
    {
      "client_id": "ding_xxxxx",
      "enabled": false,
      "platform": "dingtalk-connector",
      "platform_specific": {}
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
