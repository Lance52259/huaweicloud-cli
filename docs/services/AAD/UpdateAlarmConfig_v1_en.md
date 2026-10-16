# UpdateAlarmConfig

Updating Alarm Config

- Service: AAD (AAD)
- API Version: v1
- Request: `POST /v1/cnad/alarm-config`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --topic_urn
    required    string    body    topic urn of SMN
```

## Examples

```bash
hcloud AAD UpdateAlarmConfig/v1 --cli-profile=profileName --topic_urn=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  topic_urn
    string    topic urn of SMN
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "topic_urn": "urn:smn:cn-north-7:4229e3e5b9014d978b208b971f2e0e0c:DDos_test"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
