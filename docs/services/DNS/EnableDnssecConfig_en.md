# EnableDnssecConfig

This API is used to enable DNSSEC for a public zone.

**[Public zones are global resources. Select the CN North-Beijing4 (cn-north-4) region.](tag:hws)**
**[Public zones are global resources. Select the AP-Singapore (ap-southeast-3) region.](tag:hws_hk)**

- Service: DNS (DNS)
- API Version: v2
- Request: `POST /v2/zones/{{zone_id}}/enable-dnssec`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --zone_id
    required    string    path    Public zone ID
```

## Examples

```bash
hcloud DNS EnableDnssecConfig --cli-profile=profileName --zone_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 202) fields:

```text
  zone_name
    string    **Definition**
    Domain name.
    **Range**
    N/A
  key_tag
    integer    **Definition**
    Key tag.
    **Range**
    N/A
  flag
    integer    **Definition**
    Flag.
    **Range**
    N/A
  digest_algorithm
    string    **Definition**
    Digest algorithm.
    **Range**
    N/A
  digest_type
    integer    **Definition**
    Digest algorithm type.
    **Range**
    N/A
  digest
    string    **Definition**
    Digest.
    **Range**
    N/A
  signature
    string    **Definition**
    Signature algorithm.
    **Range**
    N/A
  signature_type
    integer    **Definition**
    Signature algorithm type.
    **Range**
    N/A
  ksk_public_key
    string    **Definition**
    Public key.
    **Range**
    N/A
  ds_record
    string    **Definition**
    DS record.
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
  status
    string    **Definition**
    DNSSEC status.
    **Range**
    - ENABLE: Enabled
    - DISABLE: Disabled
```

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "created_at": "2023-11-17T12:03:17.827",
  "digest": "2cb6a21bc5ea1622a24d35b94d171dcc06523daf708f6eb08c3358608e84f51c",
  "digest_algorithm": "SHA256",
  "digest_type": 2,
  "ds_record": "example.com. 300 IN DS 46576 13 2 2cb6a21bc5ea1622a24d35b94d171dcc06523daf708f6eb08c3358608e84f51c",
  "flag": 257,
  "key_tag": 46576,
  "ksk_public_key": "M7/fjwRNXwWsBxjIMZ2KzxEQ+DnhZ8pbPTn8VCcPKdrDhvV750DkFdXhuXRMLFHrXI9xjIVUugtVKgmdPIEf8w==",
  "signature": "ECDSAP256SHA256",
  "signature_type": 13,
  "status": "ENABLE",
  "updated_at": "2023-11-17T12:03:17.827",
  "zone_name": "example.com."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
