# CreateAuthorizeTxtRecordVerification

After adding a TXT record at the DNS service provider of the second-level domain, you can call this API to verify the subdomain authorization status.

**[Public zones are global resources. You need to select the CN North-Beijing4 (cn-north-4) region.](tag:hws)**
**[Public zones are global resources. You need to select the AP-Singapore (ap-southeast-3) region.](tag:hws_hk)**

- Service: DNS (DNS)
- API Version: v2
- Request: `POST /v2/authorize-txtrecord/{{id}}/verify`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --id
    required    string    path    Authorization request ID.
```

## Examples

```bash
hcloud DNS CreateAuthorizeTxtRecordVerification --cli-profile=profileName --id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  status
    string    **Definition**
    Authorization status.
    **Range**
    - **CREATED**
    - **VERIFIED**
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "status": "VERIFIED"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
