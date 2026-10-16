# ShowPrivateZoneNameServer

This API is used to query the name server information of a private zone after the private zone is created. The information includes the priority and DNS server address.

- Service: DNS (DNS)
- API Version: v2
- Request: `GET /v2/zones/{{zone_id}}/nameservers`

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
```

## Examples

```bash
hcloud DNS ShowPrivateZoneNameServer --cli-profile=profileName --zone_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  nameservers.[N].priority
    integer    **Definition**
    Priority. If the priority of a name server is set to **1**, it is used to resolve domain names in the first priority.
    **Range**
    N/A
  nameservers.[N].address
    string    **Definition**
    Address of the DNS server
    **Range**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "nameservers": [
    {
      "address": "100.125.0.81",
      "priority": 1
    },
    {
      "address": "100.125.0.82",
      "priority": 2
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
