# ShowPublicZoneNameServer

This API is used to query the name server information of a public zone after the public zone is created. The information includes the host name and priority.

**[Public zones are global resources. You need to select the CN North-Beijing4 (cn-north-4) region.](tag:hws)**
**[Public zones are global resources. You need to select the AP-Singapore (ap-southeast-3) region.](tag:hws_hk)**

- Service: DNS (DNS)
- API Version: v2
- Request: `GET 01 /v2/zones/{{zone_id}}/nameservers`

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
hcloud DNS ShowPublicZoneNameServer --cli-profile=profileName --zone_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  nameservers.[N].hostname
    string    **Definition**
    Host name
    **Range**
    N/A
  nameservers.[N].priority
    integer    **Definition**
    Priority
    **Range**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "nameservers": [
    {
      "hostname": "ns1.example.com.",
      "priority": 1
    },
    {
      "hostname": "ns2.example.com.",
      "priority": 2
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
