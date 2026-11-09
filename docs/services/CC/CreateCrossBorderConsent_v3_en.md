# CreateCrossBorderConsent

This API is used to allow users to express explicit consent for cross-border transfer of personal data.

- Service: CC (CC)
- API Version: v3
- Request: `POST /v3/{{domain_id}}/ccaas/domain-cross-border-consents`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --domain_id
    required    string    path    Account ID.
  --domain_cross_border_consent.operation
    required    string    body    Explicit consent for cross-border transfer of personal data. Only **Manually accepted** and **Manually rejected** are supported.
```

## Examples

```bash
hcloud CC CreateCrossBorderConsent/v3 --cli-profile=profileName --domain_id=value --domain_cross_border_consent.operation=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  request_id
    string    Request ID.
  domain_cross_border_consent.domain_id
    string    ID of the account that the instance belongs to.
  domain_cross_border_consent.created_at
    string    Time when the resource was created. The UTC time is in the *yyyy-MM-ddTHH:mm:ss* format.
  domain_cross_border_consent.updated_at
    string    Time when the resource was updated. The UTC time must be in the *yyyy-MM-ddTHH:mm:ss* format.
  domain_cross_border_consent.current_status
    string    Status.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "domain_cross_border_consent": {
    "created_at": "2023-01-29T06:27:50Z",
    "current_status": "Rejected by default",
    "domain_id": "a3bad42033b84e269e9bbdf67aa8e72b",
    "updated_at": "2023-01-29T06:27:50Z"
  },
  "request_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
