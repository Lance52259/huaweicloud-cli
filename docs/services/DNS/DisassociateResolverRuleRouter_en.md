# DisassociateResolverRuleRouter

This API is used to disassociate an endpoint rule from a VPC.

- Service: DNS (DNS)
- API Version: v2
- Request: `POST /v2.1/resolverrules/{{resolverrule_id}}/disassociaterouter`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --resolverrule_id
    required    string    path    ID of an endpoint rule
  --router.router_id
    required    string    body    ID of the Router (VPC) associated with the zone
```

## Examples

```bash
hcloud DNS DisassociateResolverRuleRouter --cli-profile=profileName --resolverrule_id=value --router.router_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 202) fields:

```text
  router_id
    string    **Definition**
    ID of the associated VPC
    **Range**
    N/A
  router_region
    string    **Definition**
    Region where the associated VPC is located
    **Range**
    N/A
  status
    string    **Definition**
    The status of the associated VPC.
    **Range**
    N/A
```

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "router_id": "f0791650-db8c-4a20-8a44-a06c6e24b15b",
  "router_region": "xx",
  "status": "PENDING_DELETE"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
