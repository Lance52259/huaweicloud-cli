# DisassociateRouter

This API is used to disassociate a VPC from a private zone after the private zone is created.

- Service: DNS (DNS)
- API Version: v2
- Request: `POST /v2/zones/{{zone_id}}/disassociaterouter`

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
  --router.router_id
    required    string    body    ID of the associated VPC.
  --router.router_region
    optional    string    body    Region where the associated VPC is located.
  --router.status
    optional    string    body    **Definition**
    Resource status.
    **Range**
    - ACTIVE: Normal
    - PENDING_CREATE: Creating
    - PENDING_DELETE: Deleting
    - ERROR: Failed
```

## Examples

1. Run `hcloud DNS DisassociateRouter --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DNS DisassociateRouter --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "router": {
      "router_id": "value",
      "router_region": "value",
      "status": "value"
    }
  },
  "path": {
    "zone_id": "value"
  }
}
```

```bash
hcloud DNS DisassociateRouter --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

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
