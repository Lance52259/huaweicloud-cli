# ShowRetrieval

This API is used to query the request for reclaiming a public zone.

**[Public zones are global resources. Select the CN North-Beijing4 (cn-north-4) region.](tag:hws)**
**[Public zones are global resources. Select the AP-Singapore (ap-southeast-3) region.](tag:hws_hk)**

- Service: DNS (DNS)
- API Version: v2
- Request: `GET /v2/retrieval`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --name
    required    string    query    Public zone.
```

## Examples

```bash
hcloud DNS ShowRetrieval --cli-profile=profileName --name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    The ID of the request for reclaiming a public zone.
  zone_name
    string    Domain name.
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
    string    Reclaiming status.
    
    **Range**
    
    **PENDING**: Processing
    **VERIFIED**: Verified
    **CREATED**: Reclaimed
    **EXPIRED**: Expired
  created_at
    string    Creation time.
    Format: *yyyy-MM-dd'T'HH:mm:ss.SSS*
  updated_at
    string    Update time.
    Format: *yyyy-MM-dd'T'HH:mm:ss.SSS*
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "created_at": "2016-11-17T11:56:03.439",
  "id": "a86dba5800434cc6a1bb69d5e86f3ca3",
  "record": {
    "host": "huaweiyunRetrieval",
    "value": "a86dba5800434cc6a1bb69d5e86f3ca3"
  },
  "status": "PENDING",
  "updated_at": "2016-11-17T11:56:03.439",
  "zone_name": "example.com."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
