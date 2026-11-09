# DisassociateRouter

This API is used to disassociate a VPC from a private zone after the private zone is created.

- Service: DNS (DNS)
- API Version: v2
- Request: `POST /v2/zones/{{zone_id}}/disassociaterouter`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DNS DisassociateRouter --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DNS DisassociateRouter --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "router": {
      "router_id": "string",
      "router_region": "string",
      "status": "string"
    }
  },
  "path": {
    "zone_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DNS DisassociateRouter --cli-profile=profileName --cli-jsonInput=request.json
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
