# ShowEpConfigs

Querying Service Configurations

- Service: EPS (EPS)
- API Version: v1
- Request: `GET /v1/enterprise-projects/configs`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
```

## Examples

```bash
hcloud EPS ShowEpConfigs --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  support_item.delete_ep_support
    string    Specifies whether enterprise projects can be deleted.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "support_item": {
    "delete_ep_support": false
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
