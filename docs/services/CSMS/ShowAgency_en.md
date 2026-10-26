# ShowAgency

Show agencies.

- Service: CSMS (CSMS)
- API Version: v1
- Request: `GET /v1/csms/agencies`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --secret_type
    required    string    query    Secret type
```

## Examples

```bash
hcloud CSMS ShowAgency --cli-profile=profileName --secret_type=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
