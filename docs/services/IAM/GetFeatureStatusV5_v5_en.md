# GetFeatureStatusV5

This API is used to obtain the function status of an account.

- Service: IAM (IAM)
- API Version: v5
- Request: `GET /v5/features/{{feature_name}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --feature_name
    required    string    path    Unique name of a function feature.
```

## Examples

```bash
hcloud IAM GetFeatureStatusV5/v5 --cli-profile=profileName --feature_name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "feature_status": "on"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
