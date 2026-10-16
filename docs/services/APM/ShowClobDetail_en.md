# ShowClobDetail

This API is used to obtain raw data details.

- Service: APM (APM)
- API Version: v1
- Request: `POST /v1/apm2/openapi/view/metric/get-clob-detail`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --x-business-id
    required    integer    header    Application ID.
  --clob_id
    required    string    body    CLOB ID.
  --env_id
    required    integer    body    Environment ID.
```

## Examples

```bash
hcloud APM ShowClobDetail --cli-profile=profileName --x-business-id=1 --clob_id=value --env_id=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  clob_string
    string    CLOB details.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "clob_string": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
