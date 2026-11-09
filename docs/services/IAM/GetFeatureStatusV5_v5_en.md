# GetFeatureStatusV5

This API is used to obtain the function status of an account.

- Service: IAM (IAM)
- API Version: v5
- Request: `GET /v5/features/{{feature_name}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --feature_name
    required    string    path    Unique name of a function feature.
```

## Examples

```bash
hcloud IAM GetFeatureStatusV5/v5 --cli-profile=profileName --feature_name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  feature_status
    string    Function status.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "feature_status": "on"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
