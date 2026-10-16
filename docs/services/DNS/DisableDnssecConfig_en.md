# DisableDnssecConfig

This API is used to disable DNSSEC for a public zone.

**[Public zones are global resources. Select the CN North-Beijing4 (cn-north-4) region.](tag:hws)**
**[Public zones are global resources. Select the AP-Singapore (ap-southeast-3) region.](tag:hws_hk)**

- Service: DNS (DNS)
- API Version: v2
- Request: `POST /v2/zones/{{zone_id}}/disable-dnssec`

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
hcloud DNS DisableDnssecConfig --cli-profile=profileName --zone_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 202) fields:

```text
  status
    string    **Definition**
    DNSSEC status.
    **Range**
    **DISABLE**: Disabled
```

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "status": "DISABLE"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
