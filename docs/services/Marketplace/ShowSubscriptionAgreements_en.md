# ShowSubscriptionAgreements

Querying Agreements to Be Signed for Order Placement

- Service: Marketplace (Marketplace)
- API Version: v1
- Request: `POST /api/mkp-openapi-public/global/v1/subscription-agreements-query`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --offering_id
    required    string    body    Offering id.
```

## Examples

```bash
hcloud Marketplace ShowSubscriptionAgreements --cli-profile=profileName --offering_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  error_code
    string    Return code
  error_msg
    string    Return message
  data.agreements.[N].agreement_id
    string    Agreement ID
  data.agreements.[N].name
    string    Agreement name
  data.agreements.[N].version
    string    Agreement version
  data.agreements.[N].url
    string    Agreement URL
  data.agreements.[N].content
    string    Agreement content
  data.agreements.[N].language
    string    Language
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

No built-in error code data for this service.
