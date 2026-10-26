# SignV2Agreement

Sign Agreement. Users sign through this API Agreement。This API is synchronous, with no companion API or special scenarios.

- Service: AIDataLake (AIDataLake)
- API Version: v2
- Request: `POST /v2/agreement`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --agreements.[N].agreement_name
    required    string    body    **Parameter Description**: Agreement name.
    **Constraints**: Required.
    **Value Range**: Length is 1-128 characters, combination of English letters, numbers, underscores and hyphens.
    **Default Value**: N/A.
  --agreements.[N].version
    required    string    body    **Parameter Description**: Agreement version number.
    **Constraints**: Required.
    **Value Range**: Length is 1-128 characters, combination of English letters, numbers, underscores and hyphens.
    **Default Value**: N/A.
```

## Examples

```bash
hcloud AIDataLake SignV2Agreement --cli-profile=profileName --agreements.[N].agreement_name=value --agreements.[N].version=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
