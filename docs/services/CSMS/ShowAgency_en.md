# ShowAgency

Show agencies.

- Service: CSMS (CSMS)
- API Version: v1
- Request: `GET /v1/csms/agencies`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --secret_type
    required    string    query    Secret type
```

## Examples

```bash
hcloud CSMS ShowAgency --cli-profile=profileName --secret_type=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  agency_granted
    string    Indicates whether the agency exists.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "agency_granted": "true"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
