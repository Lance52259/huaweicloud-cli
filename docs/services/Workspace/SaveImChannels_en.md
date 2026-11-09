# SaveImChannels

Configures an IM channel (DingTalk/WeCom/Lark/WeWork).

- Service: Workspace (Workspace)
- API Version: v2
- Request: `POST /v3/ai-agents/im-channels`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace SaveImChannels --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace SaveImChannels --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "id": "1234567890",
    "im_channels": [
      {
        "client_id": "cli_xxxxx",
        "client_secret": "my_secret_key",
        "enabled": true,
        "platform": "feishu",
        "platform_specific": {
          "{*}": "value"
        }
      }
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Workspace SaveImChannels --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
