# CreateAuthorizeTxtRecord

When you create a subdomain, the system displays a message indicating that the domain conflicts with that of another tenant and you need to add a TXT record for verification. You can call the API to generate the TXT record verification information for the subdomain.

**[Public zones are global resources. You need to select the CN North-Beijing4 (cn-north-4) region.](tag:hws)**
**[Public zones are global resources. You need to select the AP-Singapore (ap-southeast-3) region.](tag:hws_hk)**

> After the TXT record verification information is generated, go to the DNS service provider of the second-level domain to which the subdomain belongs and add a TXT record. The name and value of the TXT record must be the same as the verification information.

- Service: DNS (DNS)
- API Version: v2
- Request: `POST /v2/authorize-txtrecord`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --zone_name
    required    string    body    **Definition**
    Subdomain to be created.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default value**
    N/A
```

## Examples

```bash
hcloud DNS CreateAuthorizeTxtRecord --cli-profile=profileName --zone_name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    **Definition**
    Authorization request ID.
    **Range**
    N/A
  zone_name
    string    **Definition**
    Subdomain to be created.
    **Range**
    N/A
  record.host
    string    **Definition**
    Name of the record set.
    **Range**
    N/A
  record.value
    string    **Definition**
    Value of the record set.
    **Range**
    N/A
  status
    string    **Definition**
    Authorization status.
    **Range**
    - **CREATED**
    - **VERIFIED**
  second_level_zone_name
    string    **Definition**
    Second-level domain to which the subdomain belongs.
    **Range**
    N/A
  created_at
    string    **Definition**
    Creation time.
    Format: *yyyy-MM-dd'T'HH:mm:ss.SSS*
    **Range**
    N/A
  updated_at
    string    **Definition**
    Update time.
    Format: *yyyy-MM-dd'T'HH:mm:ss.SSS*
    **Range**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "created_at": "2016-11-17T11:56:03.439",
  "id": "a86dba5800434cc6a1bb69d5e86f3ca3",
  "record": {
    "host": "authorize-aa6c2459738d403daf37a3b206197ea1",
    "value": "a86dba5800434cc6a1bb69d5e86f3ca3"
  },
  "second_level_zone_name": "example.com.",
  "status": "CREATED",
  "updated_at": "2016-11-17T11:56:03.439",
  "zone_name": "www.example.com."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
