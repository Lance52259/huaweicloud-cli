# SaveImChannels

Configures an IM channel (DingTalk/WeCom/Lark/WeWork).

- Service: Workspace (Workspace)
- API Version: v2
- Request: `POST /v3/ai-agents/im-channels`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --id
    required    string    body    Primary key ID of the agent instance.
  --im_channels.[N].platform
    required    string    body    IM platform type. The value can be **wecom**, **feishu**, or **dingtalk-connector**.
  --im_channels.[N].client_id
    optional    string    body    Client ID.
  --im_channels.[N].client_secret
    optional    string    body    Client secret.
  --im_channels.[N].enabled
    optional    boolean    body    Whether the status is enabled.
  --im_channels.[N].platform_specific.{*}
    optional    string    body    Extended platform configuration.
```

## Examples

1. Run `hcloud Workspace SaveImChannels --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace SaveImChannels --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "id": "value",
    "im_channels": [
      {
        "client_id": "value",
        "client_secret": "value",
        "enabled": true,
        "platform": "value",
        "platform_specific": {
          "{*}": "value"
        }
      }
    ]
  }
}
```

```bash
hcloud Workspace SaveImChannels --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  config_ids.[N]
    array<string>    Configuration ID list.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "config_ids": [
    "1001",
    "1002"
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
