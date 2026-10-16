# ShowRetrievalVerification

This API is used to query the public zone reclaiming result.

**[Public zones are global resources. Select the CN North-Beijing4 (cn-north-4) region.](tag:hws)**
**[Public zones are global resources. Select the AP-Singapore (ap-southeast-3) region.](tag:hws_hk)**

- Service: DNS (DNS)
- API Version: v2
- Request: `GET /v2/retrieval/verification/{{id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --id
    required    string    path    The ID of the request for reclaiming a public zone.
```

## Examples

```bash
hcloud DNS ShowRetrievalVerification --cli-profile=profileName --id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    The ID of the request for reclaiming a public zone.
  status
    string    Reclaiming status.
    
    **Range**
    
    **PENDING**: Processing
    **CREATED**: Reclaimed
  updated_at
    string    Update time.
    Format: *yyyy-MM-dd'T'HH:mm:ss.SSS*
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "id": "a86dba5800434cc6a1bb69d5e86f3ca3",
  "status": "PENDING",
  "updated_at": "2016-11-17T11:56:03.439"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
