# ShowDomainDetection

This API is used to query domain name check results of a public zone.

**[Public zones are global resources. Select the CN North-Beijing4 (cn-north-4) region.](tag:hws)**
**[Public zones are global resources. Select the AP-Singapore (ap-southeast-3) region.](tag:hws_hk)**

- Service: DNS (DNS)
- API Version: v2
- Request: `GET /v2.1/zones/{{zone_id}}/detection`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --zone_id
    required    string    path    **Definition**
    Zone ID
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --domain_name
    required    string    query    The name of the record set to be checked.
  --type
    optional    string    query    **Definition**
    The type of the record set to be checked.
    **Range**
    - MX: maps domain names to email servers.
    - CNAME: maps one domain name to another domain name or multiple domain names to one domain name.
    - TXT: stores text-based information associated with a domain name.
```

## Examples

```bash
hcloud DNS ShowDomainDetection --cli-profile=profileName --zone_id=value --domain_name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  domain_name
    string    The name of the record set to be checked.
  type
    string    **Definition**
    The type of the record set to be checked.
    **Range**
    - MX: maps domain names to email servers.
    - CNAME: maps one domain name to another domain name or multiple domain names to one domain name.
    - TXT: stores text-based information associated with a domain name.
  status
    string    **Definition**
    Domain name check result.
    **Range**
    - OK: The resolution is successful.
    - FAILED: Whois query failed.
    - NOT_REGISTERED: The domain name is not registered.
    - CANNOT_RESOLVE: The domain name cannot be resolved.
    - NOT_HWDNS: The domain name is not hosted on Huawei Cloud.
    - NO_WEBSITE_RECORD: No website record set is configured.
    - NO_EMAIL_RECORD: No email record set is configured.
    - NO_DEFAULT_VIEW: No default record set is configured.
    - NOT_EFFECT: The authoritative server is not applied.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "domain_name": "pop3.example.com.",
  "status": "OK",
  "type": "TXT"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
