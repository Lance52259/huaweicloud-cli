# CreateAgreement

Current application scenario:
Collect cloud-out traffic fees for all physical connections of tenants (excluding free-of-charge tenants and free-of-charge physical connections). 
The action defined in this scenario is,Record the agreement signed by the tenant and update the status of outgoing cloud traffic fees 
for all physical connections of the tenant to Collected.

- Service: DC (DC)
- API Version: v3
- Request: `POST /v3/{{domain_id}}/dcaas/agreement`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --domain_id
    required    string    path    domain_id
  --agreement.agreement_type
    required    string    body    Specifies the agreement type. **DC_OUT_TRAFFIC_FEE_CONFIRM**: outbound traffic billing notification
  --agreement.url
    optional    string    body    Specifies the agreement URL.
```

## Examples

```bash
hcloud DC CreateAgreement --cli-profile=profileName --domain_id=value --agreement.agreement_type=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  agreement.domain_id
    string    domain id
  agreement.agreement_id
    string    Specifies the agreement ID.
  agreement.agreement_type
    string    Specifies the agreement type. **DC_OUT_TRAFFIC_FEE_CONFIRM**: outbound traffic billing notification
  agreement.agreement_status
    string    Specifies the agreement status.
    
    - **SIGNED**: The agreement has been signed.
    - **UNSIGNED**: The agreement has not been signed.
  agreement.url
    string    Specifies the agreement URL.
  agreement.signed_time
    string    Specifies the time when the agreement is signed.
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "agreement": {
    "agreement_id": "string",
    "agreement_status": "SIGNED",
    "agreement_type": "DC_OUT_TRAFFIC_FEE_CONFIRM",
    "domain_id": "string",
    "signed_time": "string",
    "url": "string"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
